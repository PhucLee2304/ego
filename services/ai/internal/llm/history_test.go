package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestChatWithHistorySendsAlternatingTurns(t *testing.T) {
	client := NewClient("test-key", "test-model")
	var request geminiRequest
	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"parts":[{"text":"answer"}]}}]}`)),
			Header:     make(http.Header),
		}, nil
	})
	messages := []Message{{Role: "user", Text: "First question"}, {Role: "model", Text: "First answer"}, {Role: "user", Text: "Follow-up"}}
	answer, err := client.ChatWithHistory(context.Background(), messages)
	if err != nil || answer != "answer" || len(request.Contents) != 3 {
		t.Fatalf("unexpected provider call: answer=%q err=%v request=%#v", answer, err, request)
	}
	for i, message := range messages {
		if request.Contents[i].Role != message.Role || request.Contents[i].Parts[0].Text != message.Text {
			t.Fatalf("turn %d was not forwarded: %#v", i, request.Contents[i])
		}
	}
	if request.SystemInstruction == nil || len(request.SystemInstruction.Parts) == 0 {
		t.Fatal("AI Tutor system prompt missing")
	}
}
