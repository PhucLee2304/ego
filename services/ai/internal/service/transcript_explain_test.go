package service

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"ego/services/ai/internal/dto"
)

func TestExplainTranscriptUsesCompletePunctuatedSegment(t *testing.T) {
	llm := &grammarLLMStub{}
	content := "Wait, what happened? She ran into an old friend yesterday."
	response, httpErr := (&service{llmClient: llm}).ExplainTranscript(
		context.Background(), dto.TranscriptExplainRequest{Content: content},
	)
	if httpErr != nil || response == nil || !strings.Contains(llm.prompt, content) ||
		!strings.Contains(llm.system, "Vietnamese") || strings.Contains(llm.prompt, "<selected_text>") {
		t.Fatalf("complete segment was not sent to transcript tutor: response=%#v err=%v prompt=%q", response, httpErr, llm.prompt)
	}
}

func TestExplainTranscriptRejectsEmptyAndOversizedSegments(t *testing.T) {
	for _, content := range []string{"  ", strings.Repeat("word ", 301)} {
		llm := &grammarLLMStub{}
		_, httpErr := (&service{llmClient: llm}).ExplainTranscript(
			context.Background(), dto.TranscriptExplainRequest{Content: content},
		)
		if httpErr == nil || httpErr.StatusCode != http.StatusBadRequest || llm.prompt != "" {
			t.Fatalf("expected validation error without AI call for segment of %d bytes: %v", len(content), httpErr)
		}
	}
}
