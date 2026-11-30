package service

import (
	"context"
	"net/http"
	"testing"

	"ego/services/ai/internal/dto"
)

type studyPlanLLMStub struct {
	answer string
	calls  int
}

func (s *studyPlanLLMStub) Chat(context.Context, string) (string, error) { return "", nil }
func (s *studyPlanLLMStub) ChatWithSystem(_ context.Context, _, _ string) (string, error) {
	s.calls++
	return s.answer, nil
}

func validPlanRequest() dto.StudyPlanRequest {
	return dto.StudyPlanRequest{
		ExamType: "TOEIC",
		Attempts: []dto.StudyPlanAttempt{
			{AttemptID: 3, ExamID: 1, Score: 450, Parts: []dto.ErrorDNAPart{{Part: "5", Total: 2, Correct: 1, Wrong: 1}}},
			{AttemptID: 2, ExamID: 2, Score: 420, Parts: []dto.ErrorDNAPart{{Part: "5", Total: 2, Correct: 1, Unanswered: 1}}},
			{AttemptID: 1, ExamID: 1, Score: 400, Parts: []dto.ErrorDNAPart{{Part: "5", Total: 2, Correct: 1, Wrong: 1}}},
		},
		Trend:           "rising",
		RepeatedExam:    true,
		RecurringErrors: []dto.StudyPlanRecurringError{{Part: "5", Attempts: 3, Wrong: 2, Unanswered: 1}},
		Samples:         []dto.ErrorDNAMistake{{QuestionID: 12, Part: "5", Explanation: "Third person singular requires -s."}},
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
	req.Samples = []dto.ErrorDNAMistake{{QuestionID: 12, Part: "3", Explanation: "Listening transcript."}}
	result, httpErr := (&service{llmClient: llm}).CreateStudyPlan(context.Background(), req)
	if httpErr != nil || result.Steps[0].GrammarUnitID != nil {
		t.Fatalf("expected no grammar link: %#v, %v", result, httpErr)
	}
}
