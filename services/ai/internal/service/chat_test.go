package service

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ego/services/ai/internal/dto"
	"ego/services/ai/internal/llm"
	"ego/services/ai/internal/model"

	"gorm.io/gorm"
)

type chatLLMStub struct {
	messages []llm.Message
	answer   string
	err      error
}

func (f *chatLLMStub) ChatWithHistory(_ context.Context, messages []llm.Message) (string, error) {
	f.messages = append([]llm.Message(nil), messages...)
	return f.answer, f.err
}

type chatRepoStub struct {
	conversation *model.ChatConversation
	messages     []model.ChatMessage
	saved        bool
	savedUser    string
	savedID      uint
	savedQ       string
	savedA       string
}

func (f *chatRepoStub) GetConversation(_ context.Context, userID string, id uint) (*model.ChatConversation, error) {
	if f.conversation == nil || f.conversation.ID != id || f.conversation.UserID != userID {
		return nil, gorm.ErrRecordNotFound
	}
	return f.conversation, nil
}

func (f *chatRepoStub) GetRecentMessages(context.Context, uint, int) ([]model.ChatMessage, error) {
	return f.messages, nil
}

func (f *chatRepoStub) SaveTurn(_ context.Context, userID string, id uint, question, answer string) (uint, error) {
	f.saved, f.savedUser, f.savedID, f.savedQ, f.savedA = true, userID, id, question, answer
	if id == 0 {
		return 19, nil
	}
	return id, nil
}

func (f *chatRepoStub) ListConversations(context.Context, string, int, int) ([]model.ChatConversation, int64, error) {
	return nil, 0, nil
}

func (f *chatRepoStub) GetMessages(context.Context, uint, int, int) ([]model.ChatMessage, int64, error) {
	return nil, 0, nil
}

func (f *chatRepoStub) DeleteConversation(context.Context, string, uint) error { return nil }

func TestChatSendsEarlierTurnsAndSavesAnswer(t *testing.T) {
	id := uint(7)
	repo := &chatRepoStub{
		conversation: &model.ChatConversation{ID: id, UserID: "learner"},
		messages: []model.ChatMessage{
			{Role: "user", Content: "What is present perfect?"},
			{Role: "model", Content: "It describes a past event relevant now."},
		},
	}
	ai := &chatLLMStub{answer: "For example: I have finished my homework."}
	svc := &service{repo: repo, chatClient: ai}
	resp, httpErr := svc.Chat(context.Background(), "learner", dto.ChatRequest{Message: " Give an example ", ConversationID: &id})
	if httpErr != nil || resp == nil || resp.ConversationID != id || resp.Answer != ai.answer {
		t.Fatalf("unexpected chat response: %#v, %v", resp, httpErr)
	}
	want := []llm.Message{
		{Role: "user", Text: "What is present perfect?"},
		{Role: "model", Text: "It describes a past event relevant now."},
		{Role: "user", Text: "Give an example"},
	}
	if !reflect.DeepEqual(ai.messages, want) || !repo.saved || repo.savedUser != "learner" || repo.savedID != id || repo.savedQ != "Give an example" || repo.savedA != ai.answer {
		t.Fatalf("context or saved turn is wrong: messages=%#v, repo=%#v", ai.messages, repo)
	}
}

func TestChatRejectsAnotherUsersConversationBeforeCallingAI(t *testing.T) {
	id := uint(7)
	repo := &chatRepoStub{conversation: &model.ChatConversation{ID: id, UserID: "owner"}}
	ai := &chatLLMStub{answer: "answer"}
	_, httpErr := (&service{repo: repo, chatClient: ai}).Chat(context.Background(), "other", dto.ChatRequest{Message: "question", ConversationID: &id})
	if httpErr == nil || httpErr.StatusCode != http.StatusNotFound || ai.messages != nil || repo.saved {
		t.Fatalf("conversation ownership was not enforced: error=%v, ai=%#v, saved=%v", httpErr, ai.messages, repo.saved)
	}
}

func TestChatDoesNotSaveFailedProviderResponse(t *testing.T) {
	repo := &chatRepoStub{}
	ai := &chatLLMStub{err: errors.New("provider unavailable")}
	_, httpErr := (&service{repo: repo, chatClient: ai}).Chat(context.Background(), "learner", dto.ChatRequest{Message: "question"})
	if httpErr == nil || httpErr.StatusCode != http.StatusInternalServerError || repo.saved {
		t.Fatalf("failed response was saved: %v", httpErr)
	}
}

func TestChatOriginalRequestStartsNewConversation(t *testing.T) {
	repo := &chatRepoStub{}
	ai := &chatLLMStub{answer: "A noun names something."}
	resp, httpErr := (&service{repo: repo, chatClient: ai}).Chat(context.Background(), "learner", dto.ChatRequest{Message: "What is a noun?"})
	if httpErr != nil || resp == nil || resp.ConversationID != 19 || resp.Answer != ai.answer || repo.savedID != 0 {
		t.Fatalf("original request did not create conversation: response=%#v err=%v repo=%#v", resp, httpErr, repo)
	}
	if !reflect.DeepEqual(ai.messages, []llm.Message{{Role: "user", Text: "What is a noun?"}}) {
		t.Fatalf("new conversation included unexpected context: %#v", ai.messages)
	}
}
