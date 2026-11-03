package rest

import (
	"time"
	"uuid"

	"github.com/dev/anki/internal/cards/domain"
	"github.com/dev/anki/internal/cards/usecase"
)

type cardRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (r cardRequest) input() usecase.CardInput {
	return usecase.CardInput{Title: r.Title, Content: r.Content}
}

type cardResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userId"`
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
