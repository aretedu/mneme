package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
)

type cardRequest struct {
	DeckID  uuid.UUID `json:"deckId"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
}

func (r cardRequest) input() usecase.CardInput {
	return usecase.CardInput{DeckID: r.DeckID, Title: r.Title, Content: r.Content}
}

type cardResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userId"`
	DeckID    uuid.UUID `json:"deckId"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type listResponse struct {
	Cards []cardResponse `json:"cards"`
}

func toCardResponse(card domain.Card) cardResponse {
	return cardResponse{
		ID:        card.ID,
		UserID:    card.UserID,
		DeckID:    card.DeckID,
		Title:     card.Title,
		Content:   card.Content,
		CreatedAt: card.CreatedAt,
		UpdatedAt: card.UpdatedAt,
	}
}

func toListResponse(cards []domain.Card) listResponse {
	out := make([]cardResponse, 0, len(cards))
	for _, card := range cards {
		out = append(out, toCardResponse(card))
	}
	return listResponse{Cards: out}
}
