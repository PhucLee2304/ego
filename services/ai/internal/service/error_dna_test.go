package service

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"ego/services/ai/internal/dto"
)

type errorDNALLMStub struct {
	answer string
	calls  int
	input  string
}

func (f *errorDNALLMStub) Chat(context.Context, string) (string, error) { return "", nil }
func (f *errorDNALLMStub) ChatWithSystem(_ context.Context, _, input string) (string, error) {
	f.calls++
	f.input = input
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

func TestAnalyzeErrorDNAIncludesOverallCountsAndAllowsFiveNextSteps(t *testing.T) {
	llm := &errorDNALLMStub{answer: `{"summary":"Review this attempt in more detail.","nextSteps":["one","two","three","four","five","six"],"grammar":[]}`}
	req := dto.ErrorDNARequest{
		ExamType: "TOEIC",
		Parts: []dto.ErrorDNAPart{
			{Part: "5", Total: 3, Correct: 1, Wrong: 1, Unanswered: 1},
			{Part: "6", Total: 2, Correct: 1, Wrong: 1},
		},
		Mistakes: []dto.ErrorDNAMistake{{QuestionID: 12, Part: "5", Question: "He ___ here.", Selected: "go", Correct: "goes", Explanation: "Use goes."}},
	}
	result, httpErr := (&service{llmClient: llm}).AnalyzeErrorDNA(context.Background(), req)
	if httpErr != nil || result == nil || len(result.NextSteps) != 5 || result.NextSteps[4] != "five" {
		t.Fatalf("unexpected steps: %#v, %v", result, httpErr)
	}
	var input struct {
		Overall errorDNAOverall `json:"overall"`
	}
	if err := json.Unmarshal([]byte(llm.input), &input); err != nil {
		t.Fatal(err)
	}
	if input.Overall != (errorDNAOverall{Total: 5, Correct: 2, Wrong: 2, Unanswered: 1}) {
		t.Fatalf("wrong overall counts: %#v", input.Overall)
	}
}
