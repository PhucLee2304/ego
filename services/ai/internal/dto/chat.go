package dto

type ChatRequest struct {
	Message        string `json:"message" validate:"required,min=1,max=2000"`
	ConversationID *uint  `json:"conversationId,omitempty"`
}

type ChatResponse struct {
	Answer         string `json:"answer"`
	ConversationID uint   `json:"conversationId"`
}
