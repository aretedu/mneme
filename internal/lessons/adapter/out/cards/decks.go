package cards

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
)

type Decks struct {
	client  cardsv1.DeckContentServiceClient
	timeout time.Duration
}

var _ usecase.Decks = Decks{}

func NewDecks(client cardsv1.DeckContentServiceClient, timeout time.Duration) Decks {
	return Decks{client: client, timeout: timeout}
}

func (d Decks) Cards(ctx context.Context, ownerID, deckID uuid.UUID, limit int) (usecase.Deck, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	resp, err := d.client.ListDeckCards(ctx, &cardsv1.ListDeckCardsRequest{UserId: ownerID.String(), DeckId: deckID.String(), Limit: int32(limit)})
	if status.Code(err) == codes.NotFound {
		return usecase.Deck{}, domain.ErrDeckNotFound
	}
	if err != nil {
		return usecase.Deck{}, fmt.Errorf("list deck cards: %w", err)
	}
	deck := usecase.Deck{Name: resp.GetDeckName(), Truncated: resp.GetTruncated(), Cards: make([]usecase.Card, 0, len(resp.GetCards()))}
	for _, c := range resp.GetCards() {
		id, err := uuid.Parse(c.GetId())
		if err != nil {
			return usecase.Deck{}, fmt.Errorf("cards returned an invalid card id %q", c.GetId())
		}
		deck.Cards = append(deck.Cards, usecase.Card{ID: id, Front: side(c.GetFront()), Back: side(c.GetBack())})
	}
	return deck, nil
}

func side(s *cardsv1.SpokenSide) usecase.Side {
	return usecase.Side{Text: s.GetText(), Voice: s.GetVoice(), Language: s.GetLanguage()}
}
