package repository

import (
	"context"
	"strings"
	"time"

	"ego/services/ai/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	GetConversation(ctx context.Context, userID string, id uint) (*model.ChatConversation, error)
	ListConversations(ctx context.Context, userID string, limit, offset int) ([]model.ChatConversation, int64, error)
	GetMessages(ctx context.Context, conversationID uint, limit, offset int) ([]model.ChatMessage, int64, error)
	GetRecentMessages(ctx context.Context, conversationID uint, limit int) ([]model.ChatMessage, error)
	SaveTurn(ctx context.Context, userID string, conversationID uint, question, answer string) (uint, error)
	DeleteConversation(ctx context.Context, userID string, id uint) error
}

type repository struct{ db *gorm.DB }

func New(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) GetConversation(ctx context.Context, userID string, id uint) (*model.ChatConversation, error) {
	var conversation model.ChatConversation
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&conversation).Error
	return &conversation, err
}

func (r *repository) ListConversations(ctx context.Context, userID string, limit, offset int) ([]model.ChatConversation, int64, error) {
	base := r.db.WithContext(ctx).Model(&model.ChatConversation{}).Where("user_id = ?", userID)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	conversations := make([]model.ChatConversation, 0)
	err := base.Order("updated_at DESC, id DESC").Limit(limit).Offset(offset).Find(&conversations).Error
	return conversations, total, err
}

func (r *repository) GetMessages(ctx context.Context, conversationID uint, limit, offset int) ([]model.ChatMessage, int64, error) {
	base := r.db.WithContext(ctx).Model(&model.ChatMessage{}).Where("conversation_id = ?", conversationID)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	messages := make([]model.ChatMessage, 0)
	err := base.Order("id DESC").Limit(limit).Offset(offset).Find(&messages).Error
	reverse(messages)
	return messages, total, err
}

func (r *repository) GetRecentMessages(ctx context.Context, conversationID uint, limit int) ([]model.ChatMessage, error) {
	messages := make([]model.ChatMessage, 0)
	err := r.db.WithContext(ctx).Where("conversation_id = ?", conversationID).
		Order("id DESC").Limit(limit).Find(&messages).Error
	reverse(messages)
	return messages, err
}

func (r *repository) SaveTurn(ctx context.Context, userID string, conversationID uint, question, answer string) (uint, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if conversationID == 0 {
			conversation := model.ChatConversation{UserID: userID, Title: titleFromQuestion(question)}
			if err := tx.Create(&conversation).Error; err != nil {
				return err
			}
			conversationID = conversation.ID
		} else {
			var conversation model.ChatConversation
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
				return err
			}
		}
		messages := []model.ChatMessage{
			{ConversationID: conversationID, Role: "user", Content: question},
			{ConversationID: conversationID, Role: "model", Content: answer},
		}
		if err := tx.Create(&messages).Error; err != nil {
			return err
		}
		return tx.Model(&model.ChatConversation{}).Where("id = ?", conversationID).
			Update("updated_at", time.Now().UTC()).Error
	})
	return conversationID, err
}

func (r *repository) DeleteConversation(ctx context.Context, userID string, id uint) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&model.ChatConversation{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func reverse(messages []model.ChatMessage) {
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
}

func titleFromQuestion(question string) string {
	runes := []rune(strings.Join(strings.Fields(question), " "))
	if len(runes) > 80 {
		runes = runes[:80]
	}
	return string(runes)
}

var _ Repository = (*repository)(nil)
