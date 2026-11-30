package service

import (
	"context"
	"net/http"
	"testing"

	"ego/services/ai/internal/dto"
)

type errorDNALLMStub struct {
	answer string
	calls  int
}

func (f *errorDNALLMStub) Chat(context.Context, string) (string, error) { return "", nil }
func (f *errorDNALLMStub) ChatWithSystem(_ context.Context, _, _ string) (string, error) {
	f.calls++
	return f.answer, nil
}

func TestAnalyzeErrorDNAFiltersInventedAndUnrelatedGrammar(t *testing.T) {
	llm := &errorDNALLMStub{answer: `{"summary":"Cần ôn ngữ pháp.","nextSteps":["Xem lại câu sai"],"grammar":[{"unitId":7,"reason":"Hòa hợp chủ vị","questionIds":[12]},{"unitId":9,"reason":"Không có trong catalog","questionIds":[12]},{"unitId":7,"reason":"Không phải Reading","questionIds":[13]}]}`}
	req := dto.ErrorDNARequest{
		ExamType: "TOEIC",
		Parts:    []dto.ErrorDNAPart{{Part: "5", Total: 2, Correct: 0, Wrong: 1, Unanswered: 1}},
		Mistakes: []dto.ErrorDNAMistake{
			{QuestionID: 12, Part: "5", Question: "He ___ here.", Selected: "go", Correct: "goes", Explanation: "Third person singular takes -s."},
			{QuestionID: 13, Part: "3", Question: "Who?", Selected: "A", Correct: "B"},
		},
		GrammarUnits: []dto.ErrorDNAGrammarUnit{{ID: 7, Title: "Subject Verb Agreement"}},
	}
	result, httpErr := (&service{llmClient: llm}).AnalyzeErrorDNA(context.Background(), req)
	if httpErr != nil || llm.calls != 1 || len(result.Grammar) != 1 || result.Grammar[0].UnitID != 7 || result.Grammar[0].QuestionIDs[0] != 12 {
		t.Fatalf("unexpected filtered result: %#v, %v", result, httpErr)
	}
}

func TestAnalyzeErrorDNARejectsInvalidCountsBeforeCallingAI(t *testing.T) {
	llm := &errorDNALLMStub{}
	_, httpErr := (&service{llmClient: llm}).AnalyzeErrorDNA(context.Background(), dto.ErrorDNARequest{
		ExamType: "TOEIC", Parts: []dto.ErrorDNAPart{{Part: "5", Total: 2, Wrong: 1}},
	})
	if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.calls != 0 {
		t.Fatalf("expected validation error without AI call: %v", httpErr)
	}
}
