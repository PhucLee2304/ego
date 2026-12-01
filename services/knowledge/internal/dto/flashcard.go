package dto

import (
	"time"

	"ego/services/knowledge/internal/model"
)

type CreateDeckBody struct {
	Name        string  `json:"name"        validate:"required,notblank"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
}

type UpdateDeckBody struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
}

type SaveWordToDecksBody struct {
	WordID      uint    `json:"wordId"      validate:"required"`
	DeckIDs     []uint  `json:"deckIds"`
	NewDeckName *string `json:"newDeckName"`
	Note        *string `json:"note"`
}

type ReviewCardBody struct {
	Rating       string `json:"rating"       validate:"required,oneof=again hard good easy"`
	ReviewTimeMs int    `json:"reviewTimeMs"`
}

type WordSaveStatusQuery struct {
	WordID uint `schema:"wordId" validate:"required"`
}

type UpdateFlashcardNoteBody struct {
	Note *string `json:"note"`
}

type DeckResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Color       *string   `json:"color"`
	CardCount   int       `json:"cardCount"`
	DueCount    int       `json:"dueCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type WordSaveStatusResponse struct {
	WordID         uint   `json:"wordId"`
	IsSaved        bool   `json:"isSaved"`
	SavedInDeckIDs []uint `json:"savedInDeckIds"`
}

type ReviewCardResponse struct {
	CardID       uint      `json:"cardId"`
	NextReviewAt time.Time `json:"nextReviewAt"`
	IntervalDays int       `json:"intervalDays"`
	Repetitions  int       `json:"repetitions"`
	Status       string    `json:"status"`
}

type Flashcard struct {
	ID             uint       `json:"id"`
	DeckID         uint       `json:"deckId"`
	WordID         uint       `json:"wordId"`
	Note           *string    `json:"note"`
	Status         string     `json:"status"`
	IntervalDays   int        `json:"intervalDays"`
	EaseFactor     float64    `json:"easeFactor"`
	Repetitions    int        `json:"repetitions"`
	NextReviewAt   time.Time  `json:"nextReviewAt"`
	LastReviewedAt *time.Time `json:"lastReviewedAt"`
	Word           *Word      `json:"word"`
	CreatedAt      time.Time  `json:"createdAt"`
}

type FlashcardUserStats struct {
	TotalCards    int  `json:"totalCards"`
	MasteredCards int  `json:"masteredCards"`
	DueToday      int  `json:"dueToday"`
	Streak        int  `json:"streak"`
	ReviewedToday bool `json:"reviewedToday"`
}

func ToDeck(deck *model.FlashcardDeck, dueCount int) *DeckResponse {
	return &DeckResponse{
		ID:          deck.ID,
		Name:        deck.Name,
		Description: deck.Description,
		Color:       deck.Color,
		CardCount:   deck.CardCount,
		DueCount:    dueCount,
		CreatedAt:   deck.CreatedAt,
	}
}

func ToFlashcard(fc *model.Flashcard) *Flashcard {
	var w *Word
	if fc.Word.ID != 0 {
		w = ToWord(&fc.Word)
	}
	return &Flashcard{
		ID:             fc.ID,
		DeckID:         fc.DeckID,
		WordID:         fc.WordID,
		Note:           fc.Note,
		Status:         string(fc.Status),
		IntervalDays:   fc.IntervalDays,
		EaseFactor:     fc.EaseFactor,
		Repetitions:    fc.Repetitions,
		NextReviewAt:   fc.NextReviewAt,
		LastReviewedAt: fc.LastReviewedAt,
		Word:           w,
		CreatedAt:      fc.CreatedAt,
	}
}

func ToReviewResponse(fc *model.Flashcard) *ReviewCardResponse {
	return &ReviewCardResponse{
		CardID:       fc.ID,
		NextReviewAt: fc.NextReviewAt,
		IntervalDays: fc.IntervalDays,
		Repetitions:  fc.Repetitions,
		Status:       string(fc.Status),
	}
}
