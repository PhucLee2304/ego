package service

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"ego/services/ai/internal/dto"
)

func TestExplainTextUsesSelectionAndSentence(t *testing.T) {
	llm := &grammarLLMStub{}
	req := dto.TextExplainRequest{
		SelectedText: "ran into",
		ContextText:  "She ran into an old friend yesterday.",
		Source:       "grammar",
	}
	resp, httpErr := (&service{llmClient: llm}).ExplainText(context.Background(), req)
	if httpErr != nil || resp == nil {
		t.Fatalf("unexpected response: %#v, %v", resp, httpErr)
	}
	if !strings.Contains(llm.prompt, req.ContextText) || !strings.Contains(llm.prompt, req.SelectedText) ||
		!strings.Contains(llm.system, "Vietnamese") {
		t.Fatalf("selection context missing from AI request: %q", llm.prompt)
	}
}

func TestExplainTextAcceptsSubmittedSelfStudyReviewSource(t *testing.T) {
	llm := &grammarLLMStub{}
	req := dto.TextExplainRequest{
		SelectedText: "ran into",
		ContextText:  "She ran into an old friend yesterday.",
		Source:       "selfStudyReview",
	}
	_, httpErr := (&service{llmClient: llm}).ExplainText(context.Background(), req)
	if httpErr != nil || !strings.Contains(llm.prompt, "Source: selfStudyReview") {
		t.Fatalf("review context was not sent to AI: %v", httpErr)
	}
}

func TestExplainTextRejectsPostAndCommentSources(t *testing.T) {
	for _, source := range []string{"post", "postComment"} {
		t.Run(source, func(t *testing.T) {
			llm := &grammarLLMStub{}
			req := dto.TextExplainRequest{
				SelectedText: "ran into",
				ContextText:  "She ran into an old friend yesterday.",
				Source:       source,
			}
			_, httpErr := (&service{llmClient: llm}).ExplainText(context.Background(), req)
			if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.prompt != "" {
				t.Fatalf("post source should be rejected without calling AI: %v", httpErr)
			}
		})
	}
}

func TestExplainTextRejectsInvalidSelectionBeforeCallingAI(t *testing.T) {
	for _, req := range []dto.TextExplainRequest{
		{SelectedText: "", ContextText: "She ran into a friend.", Source: "grammar"},
		{SelectedText: "chào", ContextText: "She said chào.", Source: "grammar"},
		{SelectedText: "ran into", ContextText: "She met a friend.", Source: "grammar"},
		{SelectedText: "ran into", ContextText: "She ran into a friend.", Source: "exam"},
	} {
		llm := &grammarLLMStub{}
		_, httpErr := (&service{llmClient: llm}).ExplainText(context.Background(), req)
		if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.prompt != "" {
			t.Fatalf("expected validation error without AI call for %#v, got %v", req, httpErr)
		}
	}
}
