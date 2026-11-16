package app

import (
	"context"
	"errors"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-cards/internal/cards"
	cardsusecase "github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
)

const maxDeckContent = 1000

type deckContent struct {
	cardsv1.UnimplementedDeckContentServiceServer
	decks *decks.Module
	cards *cards.Module
}

func (d deckContent) ListDeckCards(ctx context.Context, req *cardsv1.ListDeckCardsRequest) (*cardsv1.ListDeckCardsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil || userID == uuid.Nil() {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user id %q", req.GetUserId())
	}
	deckID, err := uuid.Parse(req.GetDeckId())
	if err != nil || deckID == uuid.Nil() {
		return nil, status.Errorf(codes.InvalidArgument, "invalid deck id %q", req.GetDeckId())
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > maxDeckContent {
		limit = maxDeckContent
	}
	deck, err := d.decks.Get(ctx, userID, deckID)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "deck not found")
	}
	if err != nil {
		return nil, err
	}
	list, err := d.cards.List(ctx, userID, cardsusecase.ListFilter{DeckID: &deckID})
	if err != nil {
		return nil, err
	}
	resp := &cardsv1.ListDeckCardsResponse{DeckName: deck.Name, Truncated: len(list) > limit}
	if len(list) > limit {
		list = list[:limit]
	}
	for _, card := range list {
		front, back := d.cards.Spoken(card)
		resp.Cards = append(resp.Cards, &cardsv1.DeckCard{
			Id:    card.ID.String(),
			Front: &cardsv1.SpokenSide{Text: front.Text, Voice: front.Voice, Language: front.Language},
			Back:  &cardsv1.SpokenSide{Text: back.Text, Voice: back.Voice, Language: back.Language},
		})
	}
	return resp, nil
}
