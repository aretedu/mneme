package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/decks/usecase"
)

type deckRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (r deckRequest) input() usecase.DeckInput {
	return usecase.DeckInput{Name: r.Name, Description: r.Description}
}

type deckResponse struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"userId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type listResponse struct {
	Decks []deckResponse `json:"decks"`
}

func toDeckResponse(deck domain.Deck) deckResponse {
	return deckResponse{
		ID:          deck.ID,
		UserID:      deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		CreatedAt:   deck.CreatedAt,
		UpdatedAt:   deck.UpdatedAt,
	}
}

func toListResponse(decks []domain.Deck) listResponse {
	out := make([]deckResponse, 0, len(decks))
	for _, deck := range decks {
		out = append(out, toDeckResponse(deck))
	}
	return listResponse{Decks: out}
}
