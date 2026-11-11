package app

import (
	"context"
	"errors"
	"uuid"

	"github.com/dev/mneme/internal/cards"
	cardsdomain "github.com/dev/mneme/internal/cards/domain"
	cardsusecase "github.com/dev/mneme/internal/cards/usecase"
	reviewdomain "github.com/dev/mneme/internal/review/domain"
	reviewusecase "github.com/dev/mneme/internal/review/usecase"
)

type reviewCards struct {
	cards *cards.Module
}

var _ reviewusecase.Cards = reviewCards{}

func (r reviewCards) Get(ctx context.Context, userID, cardID uuid.UUID) (reviewusecase.Card, error) {
	card, err := r.cards.Get(ctx, userID, cardID)
	if errors.Is(err, cardsdomain.ErrNotFound) {
		return reviewusecase.Card{}, reviewdomain.ErrCardNotFound
	}
	if err != nil {
		return reviewusecase.Card{}, err
	}
	return toReviewCard(card), nil
}

func (r reviewCards) List(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID) ([]reviewusecase.Card, error) {
	list, err := r.cards.List(ctx, userID, cardsusecase.ListFilter{DeckID: deckID})
	if err != nil {
		return nil, err
	}

	out := make([]reviewusecase.Card, 0, len(list))
	for _, card := range list {
		out = append(out, toReviewCard(card))
	}
	return out, nil
}

func toReviewCard(card cardsdomain.Card) reviewusecase.Card {
	return reviewusecase.Card{ID: card.ID, DeckID: card.DeckID, Title: card.Title, Content: card.Content}
}
