//go:build integration

package integration_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"ego/services/ai/config"
	"ego/services/ai/database"
	"ego/services/ai/internal/model"
	"ego/services/ai/internal/repository"

	"gorm.io/gorm"
)

func TestChatHistoryIsUserScopedAndDeletedWithConversation(t *testing.T) {
	dsn := os.Getenv("AI_TEST_DSN")
	if dsn == "" {
		t.Skip("AI_TEST_DSN is not set")
	}
	db, err := database.Connect(&config.AppConfig{DSN: dsn})
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	repo := repository.New(db)
	ctx := context.Background()
	owner := "chat-test-" + time.Now().UTC().Format("20060102150405.000000000")
	id, err := repo.SaveTurn(ctx, owner, 0, "What is a noun?", "A naming word.")
	if err != nil {
		t.Fatalf("save first turn: %v", err)
	}
	t.Cleanup(func() { _ = repo.DeleteConversation(ctx, owner, id) })
	if _, err := repo.SaveTurn(ctx, owner, id, "An example?", "Book."); err != nil {
		t.Fatalf("save follow-up: %v", err)
	}
	conversations, total, err := repo.ListConversations(ctx, owner, 10, 0)
	if err != nil || total != 1 || len(conversations) != 1 || conversations[0].ID != id {
		t.Fatalf("conversation list is wrong: %#v, total=%d, err=%v", conversations, total, err)
	}
	otherConversations, otherTotal, err := repo.ListConversations(ctx, "another-user", 10, 0)
	if err != nil || otherTotal != 0 || len(otherConversations) != 0 {
		t.Fatalf("another user could list conversation: %#v, total=%d, err=%v", otherConversations, otherTotal, err)
	}
	messages, err := repo.GetRecentMessages(ctx, id, 20)
	if err != nil || len(messages) != 4 || messages[0].Role != "user" || messages[1].Role != "model" || messages[2].Content != "An example?" {
		t.Fatalf("turns were not stored in order: %#v, %v", messages, err)
	}
	page, pageTotal, err := repo.GetMessages(ctx, id, 2, 0)
	if err != nil || pageTotal != 4 || len(page) != 2 || page[0].Content != "An example?" || page[1].Content != "Book." {
		t.Fatalf("latest message page is wrong: %#v, total=%d, err=%v", page, pageTotal, err)
	}
	if _, err := repo.GetConversation(ctx, "another-user", id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("another user could read conversation: %v", err)
	}
	if _, err := repo.SaveTurn(ctx, "another-user", id, "Intrusion", "Nope"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("another user could append to conversation: %v", err)
	}
	if err := repo.DeleteConversation(ctx, "another-user", id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("another user could delete conversation: %v", err)
	}
	if err := repo.DeleteConversation(ctx, owner, id); err != nil {
		t.Fatalf("delete conversation: %v", err)
	}
	var count int64
	if err := db.Model(&model.ChatMessage{}).Where("conversation_id = ?", id).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("messages were not cascaded: count=%d err=%v", count, err)
	}
}
