package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"ego/services/ai/internal/dto"
)

type studyPlanLLMStub struct {
	answer string
	calls  int
	input  string
}

func (s *studyPlanLLMStub) Chat(context.Context, string) (string, error) { return "", nil }
func (s *studyPlanLLMStub) ChatWithSystem(_ context.Context, _, input string) (string, error) {
	s.calls++
	s.input = input
	return s.answer, nil
}

func toeicStudyParts(wrong, unanswered int) []dto.ErrorDNAPart {
	sizes := []int{6, 25, 39, 30, 30, 16, 54}
	parts := make([]dto.ErrorDNAPart, 0, len(sizes))
	for i, size := range sizes {
		part := dto.ErrorDNAPart{Part: string(rune('1' + i)), Total: size, Correct: size}
		if i == 4 {
			part.Wrong = wrong
			part.Unanswered = unanswered
			part.Correct -= wrong + unanswered
		}
		parts = append(parts, part)
	}
	return parts
}

func validPlanRequest() dto.StudyPlanRequest {
	return dto.StudyPlanRequest{
		ExamType: "TOEIC",
		Attempts: []dto.StudyPlanAttempt{
			{AttemptID: 3, ExamID: 1, Score: 450, TotalQuestions: 200, Parts: toeicStudyParts(1, 0)},
			{AttemptID: 2, ExamID: 2, Score: 420, TotalQuestions: 200, Parts: toeicStudyParts(0, 1)},
			{AttemptID: 1, ExamID: 1, Score: 400, TotalQuestions: 200, Parts: toeicStudyParts(1, 0)},
		},
		Trend:           "rising",
		RepeatedExam:    true,
		RecurringErrors: []dto.StudyPlanRecurringError{{Part: "5", Attempts: 3, Wrong: 2, Unanswered: 1}},
		Samples:         []dto.StudyPlanSample{{AttemptID: 3, QuestionID: 12, Part: "5", Explanation: "Third person singular requires -s."}},
		GrammarUnits:    []dto.ErrorDNAGrammarUnit{{ID: 7, Title: "Subject Verb Agreement"}},
	}
}

func TestCreateStudyPlanAllowsOnlyCatalogGrammar(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Can on Part 5.","steps":[{"title":"On grammar","reason":"Sai lap lai","grammarUnitId":7},{"title":"Unknown","reason":"No catalog","grammarUnitId":99}]}`}
	result, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), validPlanRequest())
	if httpErr != nil || llm.calls != 1 || len(result.Steps) != 2 || result.Steps[0].GrammarUnitID == nil || *result.Steps[0].GrammarUnitID != 7 || result.Steps[1].GrammarUnitID != nil {
		t.Fatalf("unexpected study plan: %#v, %v", result, httpErr)
	}
}

func TestCreateStudyPlanRequiresThreeValidAttemptsBeforeAI(t *testing.T) {
	llm := &studyPlanLLMStub{}
	req := validPlanRequest()
	req.Attempts = req.Attempts[:2]
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 0 {
		t.Fatalf("expected validation before AI: %v", httpErr)
	}
}

func TestCreateStudyPlanDoesNotLinkGrammarWithoutReadingEvidence(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Practice listening.","steps":[{"title":"Grammar","reason":"No reading sample","grammarUnitId":7}]}`}
	req := validPlanRequest()
	req.Samples = []dto.StudyPlanSample{{QuestionID: 12, Part: "3", Explanation: "Listening transcript."}}
	result, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || result.Steps[0].GrammarUnitID != nil {
		t.Fatalf("expected no grammar link: %#v, %v", result, httpErr)
	}
}

func TestCreateStudyPlanRejectsIncompleteTOEICParts(t *testing.T) {
	llm := &studyPlanLLMStub{}
	req := validPlanRequest()
	req.Attempts[0].Parts = req.Attempts[0].Parts[:6]
	req.Attempts[0].TotalQuestions = 146
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 0 {
		t.Fatalf("expected incomplete Part data to be rejected: %v", httpErr)
	}
}

func TestCreateStudyPlanRejectsPartTotalsThatDoNotMatchQuestionCount(t *testing.T) {
	llm := &studyPlanLLMStub{}
	req := validPlanRequest()
	req.Attempts[0].TotalQuestions = 199
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 0 {
		t.Fatalf("expected incomplete question counts to be rejected: %v", httpErr)
	}
}

func TestCreateStudyPlanRecomputesRecurringErrorsFromAllParts(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Focus on Part 5.","steps":[{"title":"Review Part 5","reason":"Two wrong answers across three tests."}]}`}
	req := validPlanRequest()
	req.RecurringErrors = []dto.StudyPlanRecurringError{{Part: "7", Attempts: 3, Wrong: 99}}
	req.RepeatedExam = false
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil {
		t.Fatal(httpErr)
	}
	var sent dto.StudyPlanRequest
	if err := json.Unmarshal([]byte(llm.input), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent.RecurringErrors) != 1 || sent.RecurringErrors[0] != (dto.StudyPlanRecurringError{Part: "5", Attempts: 3, Wrong: 2, Unanswered: 1}) || !sent.RepeatedExam {
		t.Fatalf("wrong aggregated evidence: %#v, repeated=%v", sent.RecurringErrors, sent.RepeatedExam)
	}
}

func TestCreateStudyPlanAccepts24UniqueSamplesAndRejects25(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Review mistakes.","steps":[{"title":"Practice","reason":"Review examples."}]}`}
	req := validPlanRequest()
	req.Attempts[0].Parts = toeicStudyParts(24, 0)
	req.Samples = nil
	for i := 1; i <= 24; i++ {
		req.Samples = append(req.Samples, dto.StudyPlanSample{AttemptID: 3, QuestionID: uint(i), Part: "5", Explanation: "Rule"})
	}
	if _, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req); httpErr != nil || llm.calls != 1 {
		t.Fatalf("24 samples should be accepted: %v", httpErr)
	}
	req.Samples = append(req.Samples, dto.StudyPlanSample{AttemptID: 3, QuestionID: 25, Part: "5"})
	if _, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req); httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 1 {
		t.Fatalf("25 samples should be rejected: %v", httpErr)
	}
}

func TestCreateStudyPlanKeepsTHPTFullSection(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Review grammar.","steps":[{"title":"Review rules","reason":"Three errors."}]}`}
	req := validPlanRequest()
	req.ExamType = "THPT"
	req.Samples = []dto.StudyPlanSample{{AttemptID: 3, QuestionID: 12, Part: "FULL", Explanation: "Review the verb tense."}}
	for i := range req.Attempts {
		req.Attempts[i].Score = 8
		req.Attempts[i].TotalQuestions = 40
		req.Attempts[i].Parts = []dto.ErrorDNAPart{{Part: "FULL", Total: 40, Correct: 39, Wrong: 1}}
	}
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || llm.calls != 1 {
		t.Fatalf("THPT full-section request should succeed: %v", httpErr)
	}
}

func TestCreateStudyPlanCountsDistinctErrorDNAQuestionsAcrossAttempts(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Review Part 5.","steps":[{"title":"Review agreement","reason":"Two examples suggest reviewing it.","grammarUnitId":7}]}`}
	req := validPlanRequest()
	req.Samples = nil
	req.ErrorDNA = []dto.StudyPlanErrorDNA{
		{AttemptID: 3, Summary: "Review grammar.", Grammar: []dto.ErrorDNAGrammarRecommendation{{UnitID: 7, Reason: "Verb agreement", QuestionIDs: []uint{12}}}},
		{AttemptID: 1, Summary: "Review grammar.", Grammar: []dto.ErrorDNAGrammarRecommendation{{UnitID: 7, Reason: "Verb agreement", QuestionIDs: []uint{12}}}},
	}
	req.DNAUnitEvidence = []dto.StudyPlanDNAUnitEvidence{{UnitID: 7, Repeated: true}}
	result, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || result.Steps[0].GrammarUnitID == nil {
		t.Fatalf("expected DNA-backed grammar link: %#v, %v", result, httpErr)
	}
	var sent dto.StudyPlanRequest
	if err := json.Unmarshal([]byte(llm.input), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent.DNAUnitEvidence) != 1 || sent.DNAUnitEvidence[0].Repeated || sent.DNAUnitEvidence[0].DistinctQuestions != 1 {
		t.Fatalf("same question in retaken exam must not count as recurrent: %#v", sent.DNAUnitEvidence)
	}
	req.ErrorDNA[1].AttemptID = 2
	req.ErrorDNA[1].Grammar[0].QuestionIDs = []uint{22}
	_, httpErr = (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil {
		t.Fatal(httpErr)
	}
	if err := json.Unmarshal([]byte(llm.input), &sent); err != nil {
		t.Fatal(err)
	}
	if !sent.DNAUnitEvidence[0].Repeated || sent.DNAUnitEvidence[0].Attempts != 2 || sent.DNAUnitEvidence[0].DistinctQuestions != 2 {
		t.Fatalf("distinct questions from different attempts should count: %#v", sent.DNAUnitEvidence)
	}
}

func TestCreateStudyPlanRejectsErrorDNAOutsideIncludedAttempts(t *testing.T) {
	llm := &studyPlanLLMStub{}
	req := validPlanRequest()
	req.ErrorDNA = []dto.StudyPlanErrorDNA{{AttemptID: 99, Summary: "Other exam"}}
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 0 {
		t.Fatalf("expected invalid DNA to be rejected before AI: %v", httpErr)
	}
}

func TestCreateStudyPlanPassesFiveStepsFromEachSavedErrorDNA(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Review Part 5.","steps":[{"title":"Practice","reason":"Review examples."}]}`}
	req := validPlanRequest()
	req.ErrorDNA = []dto.StudyPlanErrorDNA{
		{AttemptID: 3, Summary: "First test", NextSteps: []string{"a1", "a2", "a3", "a4", "a5"}},
		{AttemptID: 2, Summary: "Second test", NextSteps: []string{"b1", "b2", "b3", "b4", "b5"}},
	}
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || llm.calls != 1 {
		t.Fatalf("five DNA steps per attempt should be accepted: %v", httpErr)
	}
	var sent dto.StudyPlanRequest
	if err := json.Unmarshal([]byte(llm.input), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent.ErrorDNA) != 2 || len(sent.ErrorDNA[0].NextSteps) != 5 || sent.ErrorDNA[0].NextSteps[4] != "a5" || len(sent.ErrorDNA[1].NextSteps) != 5 || sent.ErrorDNA[1].NextSteps[4] != "b5" {
		t.Fatalf("saved DNA steps were truncated: %#v", sent.ErrorDNA)
	}
	req.ErrorDNA[1].NextSteps = append(req.ErrorDNA[1].NextSteps, "b6")
	_, httpErr = (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 1 {
		t.Fatalf("more than five DNA steps should be rejected before AI: %v", httpErr)
	}
}

func TestCreateStudyPlanAcceptsClippedUnicodeErrorDNA(t *testing.T) {
	llm := &studyPlanLLMStub{answer: `{"overview":"Review Part 5.","steps":[{"title":"Practice","reason":"Review examples."}]}`}
	req := validPlanRequest()
	req.ErrorDNA = []dto.StudyPlanErrorDNA{{AttemptID: 3, Summary: strings.Repeat("é", 700)}}
	_, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || llm.calls != 1 {
		t.Fatalf("a character-clipped DNA summary should be accepted: %v", httpErr)
	}
}
