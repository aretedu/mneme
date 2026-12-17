package usecase

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/kit/telemetry"
)

const maxHardCards = 8

type DeckProgress struct {
	DeckID  uuid.UUID
	Cards   int
	New     int
	Due     int
	Retired int
}

type HardCard struct {
	DeckID uuid.UUID
	Title  string
	Lapses int
}

type Progress struct {
	Decks []DeckProgress
	Hard  []HardCard
	Stats Stats
}

func (s *Service) Progress(ctx context.Context, userID uuid.UUID, query StatsQuery) (_ Progress, err error) {
	ctx, span := tracer.Start(ctx, "review.Progress")
	defer func() { telemetry.End(span, err) }()

	stats, err := s.Stats(ctx, userID, query)
	if err != nil {
		return Progress{}, err
	}

	cards, err := s.cards.List(ctx, userID, query.DeckID)
	if err != nil {
		return Progress{}, fmt.Errorf("list cards: %w", err)
	}

	out := Progress{Decks: []DeckProgress{}, Hard: []HardCard{}, Stats: stats}
	if len(cards) == 0 {
		return out, nil
	}

	ids := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		ids = append(ids, card.ID)
	}

	states, err := s.repo.ListByCards(ctx, userID, ids)
	if err != nil {
		return Progress{}, fmt.Errorf("list review states: %w", err)
	}

	byCard := make(map[uuid.UUID]domain.State, len(states))
	for _, state := range states {
		byCard[state.CardID] = state
	}

	now := s.now()
	position := map[uuid.UUID]int{}

	for _, card := range cards {
		at, seen := position[card.DeckID]
		if !seen {
			at = len(out.Decks)
			position[card.DeckID] = at

			out.Decks = append(out.Decks, DeckProgress{DeckID: card.DeckID})
		}

		deck := &out.Decks[at]
		deck.Cards++

		state, reviewed := byCard[card.ID]

		switch {
		case !reviewed || state.IsNew():
			deck.New++
		case state.IsRetired():
			deck.Retired++
			continue
		case state.IsDue(now):
			deck.Due++
		}

		if state.Lapses > 0 {
			out.Hard = append(out.Hard, HardCard{DeckID: card.DeckID, Title: card.Title, Lapses: state.Lapses})
		}
	}

	slices.SortStableFunc(out.Hard, func(a, b HardCard) int { return cmp.Compare(b.Lapses, a.Lapses) })
	out.Hard = out.Hard[:min(maxHardCards, len(out.Hard))]

	return out, nil
}
