package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"ego/platform/httpx"
	"ego/services/ai/internal/dto"
	"ego/services/ai/internal/llm"
	"ego/services/ai/internal/model"

	"gorm.io/gorm"
)

const (
	contextMessageLimit = 20
	contextRuneLimit    = 12000
)

func (s *service) Chat(ctx context.Context, userID string, req dto.ChatRequest) (*dto.ChatResponse, *httpx.HTTPError) {
	question := strings.TrimSpace(req.Message)
	if question == "" || utf8.RuneCountInString(question) > 2000 {
		return nil, httpx.NewError(http.StatusBadRequest, "message must contain 1 to 2000 characters", nil)
	}
	var conversationID uint
	if req.ConversationID != nil {
		conversationID = *req.ConversationID
		if conversationID == 0 {
			return nil, httpx.NewError(http.StatusBadRequest, "conversationId must be positive", nil)
		}
	}

	history := make([]llm.Message, 0, contextMessageLimit+1)
	if conversationID != 0 {
		if _, err := s.repo.GetConversation(ctx, userID, conversationID); err != nil {
			return nil, chatRepositoryError(err)
		}
		messages, err := s.repo.GetRecentMessages(ctx, conversationID, contextMessageLimit)
		if err != nil {
			return nil, chatRepositoryError(err)
		}
		history = append(history, boundedHistory(messages)...)
	}
	history = append(history, llm.Message{Role: "user", Text: question})
	answer, err := s.chatClient.ChatWithHistory(ctx, history)
	if err != nil {
		return nil, httpx.NewError(http.StatusInternalServerError, "[AI] Failed to get response from AI", err)
	}
	conversationID, err = s.repo.SaveTurn(ctx, userID, conversationID, question, answer)
	if err != nil {
		return nil, chatRepositoryError(err)
	}
	return &dto.ChatResponse{Answer: answer, ConversationID: conversationID}, nil
}

func (s *service) ListConversations(ctx context.Context, userID string, page, pageSize int) (*dto.ConversationsResponse, *httpx.HTTPError) {
	conversations, total, err := s.repo.ListConversations(ctx, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, chatRepositoryError(err)
	}
	items := make([]dto.ConversationSummary, 0, len(conversations))
	for _, conversation := range conversations {
		items = append(items, conversationSummary(conversation))
	}
	return &dto.ConversationsResponse{
		Conversations: items, Page: page, PageCounts: httpx.ToPageCounts(total, int32(pageSize)), Total: total,
	}, nil
}

func (s *service) GetConversation(ctx context.Context, userID string, id uint, page, pageSize int) (*dto.ConversationResponse, *httpx.HTTPError) {
	conversation, err := s.repo.GetConversation(ctx, userID, id)
	if err != nil {
		return nil, chatRepositoryError(err)
	}
	messages, total, err := s.repo.GetMessages(ctx, id, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, chatRepositoryError(err)
	}
	items := make([]dto.ChatMessage, 0, len(messages))
	for _, message := range messages {
		items = append(items, dto.ChatMessage{ID: message.ID, Role: message.Role, Content: message.Content, CreatedAt: message.CreatedAt})
	}
	return &dto.ConversationResponse{
		Conversation: conversationSummary(*conversation), Messages: items,
		Page: page, PageCounts: httpx.ToPageCounts(total, int32(pageSize)), Total: total,
	}, nil
}

func (s *service) DeleteConversation(ctx context.Context, userID string, id uint) *httpx.HTTPError {
	if err := s.repo.DeleteConversation(ctx, userID, id); err != nil {
		return chatRepositoryError(err)
	}
	return nil
}

func conversationSummary(conversation model.ChatConversation) dto.ConversationSummary {
	return dto.ConversationSummary{
		ID: conversation.ID, Title: conversation.Title,
		CreatedAt: conversation.CreatedAt, UpdatedAt: conversation.UpdatedAt,
	}
}

func chatRepositoryError(err error) *httpx.HTTPError {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return httpx.NewError(http.StatusNotFound, "conversation not found", err)
	}
	return httpx.NewError(http.StatusInternalServerError, "[DATABASE] Failed to access chat history", err)
}

func boundedHistory(messages []model.ChatMessage) []llm.Message {
	// Every saved turn has one user and one model message. Drop complete old turns
	// so the retained context starts with a user message and stays under the cap.
	start, count := 0, 0
	for _, message := range messages {
		count += utf8.RuneCountInString(message.Content)
	}
	for start+1 < len(messages) && count > contextRuneLimit {
		count -= utf8.RuneCountInString(messages[start].Content)
		count -= utf8.RuneCountInString(messages[start+1].Content)
		start += 2
	}
	history := make([]llm.Message, 0, len(messages)-start)
	for _, message := range messages[start:] {
		history = append(history, llm.Message{Role: message.Role, Text: message.Content})
	}
	return history
}
