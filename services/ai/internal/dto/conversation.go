package dto

import "time"

type ConversationSummary struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ChatMessage struct {
	ID        uint      `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type ConversationsResponse struct {
	Conversations []ConversationSummary `json:"conversations"`
	Page          int                   `json:"page"`
	PageCounts    int                   `json:"pageCounts"`
	Total         int64                 `json:"total"`
}

type ConversationResponse struct {
	Conversation ConversationSummary `json:"conversation"`
	Messages     []ChatMessage       `json:"messages"`
	Page         int                 `json:"page"`
	PageCounts   int                 `json:"pageCounts"`
	Total        int64               `json:"total"`
}
