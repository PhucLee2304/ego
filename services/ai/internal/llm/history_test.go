package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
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
	if request.GenerationConfig.MaxOutputTokens != tutorOutputTokens {
		t.Fatalf("AI Tutor output budget = %d, want %d", request.GenerationConfig.MaxOutputTokens, tutorOutputTokens)
	}
}

func TestSystemCallLimitsArePerRequest(t *testing.T) {
	client := NewClient("test-key", "test-model")
	var budgets []int
	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var payload geminiRequest
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		budgets = append(budgets, payload.GenerationConfig.MaxOutputTokens)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"parts":[{"text":"answer"}]}}]}`)),
			Header:     make(http.Header),
		}, nil
	})
	if _, err := client.ChatWithSystem(context.Background(), "system", "first"); err != nil {
		t.Fatal(err)
	}
	ctx := WithSystemCallLimits(context.Background(), 4096, 30*time.Second)
	if _, err := client.ChatWithSystem(ctx, "system", "second"); err != nil {
		t.Fatal(err)
	}
	if len(budgets) != 2 || budgets[0] != defaultSystemOutputTokens || budgets[1] != 4096 {
		t.Fatalf("unexpected output budgets: %v", budgets)
	}
}
