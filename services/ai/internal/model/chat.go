package model

import "time"

type ChatConversation struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    string `gorm:"type:text;not null;index:idx_chat_user_updated,priority:1"`
	Title     string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time     `gorm:"index:idx_chat_user_updated,priority:2"`
	Messages  []ChatMessage `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

type ChatMessage struct {
	ID             uint   `gorm:"primaryKey;index:idx_chat_message_order,priority:2"`
	ConversationID uint   `gorm:"not null;index:idx_chat_message_order,priority:1"`
	Role           string `gorm:"type:text;not null"`
	Content        string `gorm:"type:text;not null"`
	CreatedAt      time.Time
}
