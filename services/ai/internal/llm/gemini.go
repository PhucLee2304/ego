package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"ego/platform/logger"
)

const (
	geminiBaseURL             = "https://generativelanguage.googleapis.com/v1beta/models"
	defaultSystemOutputTokens = 1536
	defaultSystemTimeout      = 18 * time.Second
	tutorOutputTokens         = 2048
	tutorTimeout              = 20 * time.Second
	geminiHTTPTimeout         = 35 * time.Second
)

type usageLoggingKey struct{}
type systemCallLimitsKey struct{}

type systemCallLimits struct {
	maxOutputTokens int
	timeout         time.Duration
}

// WithSystemCallLimits overrides the response budget for one ChatWithSystem call.
func WithSystemCallLimits(ctx context.Context, maxOutputTokens int, timeout time.Duration) context.Context {
	if maxOutputTokens <= 0 || timeout <= 0 {
		return ctx
	}
	return context.WithValue(ctx, systemCallLimitsKey{}, systemCallLimits{maxOutputTokens, timeout})
}

func systemLimits(ctx context.Context) systemCallLimits {
	if limits, ok := ctx.Value(systemCallLimitsKey{}).(systemCallLimits); ok {
		return limits
	}
	return systemCallLimits{maxOutputTokens: defaultSystemOutputTokens, timeout: defaultSystemTimeout}
}

// WithUsageLogging records token usage for calls that explicitly request it.
func WithUsageLogging(ctx context.Context) context.Context {
	return context.WithValue(ctx, usageLoggingKey{}, true)
}

// systemPrompt is the persona for the AI Tutor chat.
const systemPrompt = `You are a friendly and professional English tutor who helps learners with vocabulary, grammar, and TOEIC preparation.

Response guidelines:
- Answer in English by default, even when the learner asks in Vietnamese. If the learner explicitly requests a Vietnamese answer or translation, follow that request.
- Explain clearly with concrete examples.
- For vocabulary, include pronunciation, meaning, part of speech, and an example sentence when relevant.
- For grammar, explain the structure, usage, and correct and incorrect examples when relevant.
- For TOEIC, explain the answer and useful test-taking strategies.
- Be encouraging and concise while covering the information the learner needs.`

type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewClient(apiKey, model string) *Client {
	if model == "" || model == "gemini-2.5-flash" || model == "gemini-2.5-flash-lite" {
		model = "gemini-flash-lite-latest"
	}
	return &Client{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: geminiHTTPTimeout,
		},
	}
}

type geminiRequest struct {
	SystemInstruction *systemInstruction `json:"system_instruction,omitempty"`
	Contents          []content          `json:"contents"`
	GenerationConfig  generationConfig   `json:"generationConfig"`
}

type systemInstruction struct {
	Parts []part `json:"parts"`
}

type content struct {
	Parts []part `json:"parts"`
	Role  string `json:"role,omitempty"`
}

// Message is a text turn in an AI Tutor conversation.
type Message struct {
	Role string
	Text string
}

type part struct {
	Text string `json:"text"`
}

type generationConfig struct {
	Temperature     float64 `json:"temperature"`
	MaxOutputTokens int     `json:"maxOutputTokens"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}

// ChatWithSystem gửi yêu cầu tới Gemini với system prompt tùy chỉnh.
func (c *Client) ChatWithSystem(ctx context.Context, customSystemPrompt, userMessage string) (string, error) {
	limits := systemLimits(ctx)
	candidates := []string{
		"gemini-flash-lite-latest",
		"gemini-3.5-flash-lite",
		c.model,
	}
	seen := make(map[string]bool)
	var modelsToTry []string
	for _, m := range candidates {
		if m != "" && m != "gemini-2.5-flash" && m != "gemini-2.5-flash-lite" && !seen[m] {
			seen[m] = true
			modelsToTry = append(modelsToTry, m)
		}
	}

	var lastErr error
	for _, model := range modelsToTry {
		subCtx, cancel := context.WithTimeout(ctx, limits.timeout)
		text, err := c.generateWithSystemAndModel(subCtx, model, customSystemPrompt, userMessage)
		cancel()
		if err == nil {
			return text, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return "", lastErr
}

func (c *Client) generateWithSystemAndModel(ctx context.Context, model, sysPrompt, userMessage string) (string, error) {
	reqBody := geminiRequest{
		SystemInstruction: &systemInstruction{
			Parts: []part{{Text: sysPrompt}},
		},
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: userMessage}},
			},
		},
		GenerationConfig: generationConfig{
			Temperature:     0.7,
			MaxOutputTokens: systemLimits(ctx).maxOutputTokens,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/%s:generateContent?key=%s", geminiBaseURL, model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	started := time.Now()
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to call Gemini API: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if geminiResp.Error != nil {
		return "", fmt.Errorf("gemini API error %d: %s", geminiResp.Error.Code, geminiResp.Error.Message)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from Gemini")
	}
	if ctx.Value(usageLoggingKey{}) == true {
		logger.Log.Info().Str("model", model).
			Int("promptTokens", geminiResp.UsageMetadata.PromptTokenCount).
			Int("outputTokens", geminiResp.UsageMetadata.CandidatesTokenCount).
			Dur("duration", time.Since(started)).
			Msg("[AI] Gemini system prompt generation")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

func (c *Client) Chat(ctx context.Context, userMessage string) (string, error) {
	return c.ChatWithHistory(ctx, []Message{{Role: "user", Text: userMessage}})
}

func (c *Client) ChatWithHistory(ctx context.Context, messages []Message) (string, error) {
	candidates := []string{
		"gemini-flash-lite-latest",
		"gemini-3.5-flash-lite",
		c.model,
	}
	seen := make(map[string]bool)
	var modelsToTry []string
	for _, m := range candidates {
		if m != "" && m != "gemini-2.5-flash" && m != "gemini-2.5-flash-lite" && !seen[m] {
			seen[m] = true
			modelsToTry = append(modelsToTry, m)
		}
	}

	var lastErr error
	for _, model := range modelsToTry {
		subCtx, cancel := context.WithTimeout(ctx, tutorTimeout)
		text, err := c.generateWithModel(subCtx, model, messages)
		cancel()
		if err == nil {
			return text, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return "", lastErr
}

func (c *Client) generateWithModel(ctx context.Context, model string, messages []Message) (string, error) {
	contents := make([]content, 0, len(messages))
	for _, message := range messages {
		contents = append(contents, content{Role: message.Role, Parts: []part{{Text: message.Text}}})
	}
	reqBody := geminiRequest{
		SystemInstruction: &systemInstruction{
			Parts: []part{{Text: systemPrompt}},
		},
		Contents: contents,
		GenerationConfig: generationConfig{
			Temperature:     0.7,
			MaxOutputTokens: tutorOutputTokens,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/%s:generateContent?key=%s", geminiBaseURL, model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to call Gemini API: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if geminiResp.Error != nil {
		return "", fmt.Errorf("gemini API error %d: %s", geminiResp.Error.Code, geminiResp.Error.Message)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from Gemini")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}
