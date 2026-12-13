package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/content"
)

type cardRequest struct {
	DeckID  uuid.UUID         `json:"deckId"`
	Title   string            `json:"title"`
	Content string            `json:"content"`
	Front   *content.Document `json:"front"`
	Back    *content.Document `json:"back"`
}

func (r cardRequest) input() usecase.CardInput {
	return usecase.CardInput{DeckID: r.DeckID, Title: r.Title, Content: r.Content, Front: r.Front, Back: r.Back}
}

type cardResponse struct {
	ID        uuid.UUID        `json:"id"`
	UserID    uuid.UUID        `json:"userId"`
	DeckID    uuid.UUID        `json:"deckId"`
	Title     string           `json:"title"`
	Content   string           `json:"content"`
	Front     content.Document `json:"front"`
	Back      content.Document `json:"back"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
	Image     *imageResponse   `json:"image"`
}

type imageResponse struct {
	ID     uuid.UUID `json:"id"`
	URL    string    `json:"url"`
	Width  int       `json:"width"`
	Height int       `json:"height"`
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
		Front:     card.Front,
		Back:      card.Back,
		CreatedAt: card.CreatedAt,
		UpdatedAt: card.UpdatedAt,
		Image:     toImageResponse(card),
	}
}

func toImageResponse(card domain.Card) *imageResponse {
	if card.Image == nil {
		return nil
	}

	return &imageResponse{
		ID:     card.Image.ID,
		URL:    "/api/cards/" + card.ID.String() + "/image?v=" + card.Image.ID.String(),
		Width:  card.Image.Width,
		Height: card.Image.Height,
	}
}

func toListResponse(cards []domain.Card) listResponse {
	out := make([]cardResponse, 0, len(cards))
	for _, card := range cards {
		out = append(out, toCardResponse(card))
	}

	return listResponse{Cards: out}
}
