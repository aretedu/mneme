package cards

import (
	"context"
	"errors"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards"
	cardsdomain "github.com/aretedu/mneme/internal/cards/cards/domain"
	cardsusecase "github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/decks"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	reviewdomain "github.com/aretedu/mneme/internal/cards/review/domain"
	reviewusecase "github.com/aretedu/mneme/internal/cards/review/usecase"
)

type reviewCards struct {
	cards *cards.Module
	decks *decks.Module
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

func (r reviewCards) DeckExists(ctx context.Context, userID, deckID uuid.UUID) (bool, error) {
	_, err := r.decks.Get(ctx, userID, deckID)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func toReviewCard(card cardsdomain.Card) reviewusecase.Card {
	out := reviewusecase.Card{
		ID: card.ID, DeckID: card.DeckID, Title: card.Title, Content: card.Content, Front: card.Front, Back: card.Back,
	}
	if card.Image != nil {
		out.Image = &reviewusecase.CardImage{
			URL:    "/api/cards/" + card.ID.String() + "/image?v=" + card.Image.ID.String(),
			Width:  card.Image.Width,
			Height: card.Image.Height,
		}
	}

	return out
}
