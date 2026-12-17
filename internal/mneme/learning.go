package mneme

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	reviewusecase "github.com/aretedu/mneme/internal/cards/review/usecase"
)

const (
	progressDays     = 30
	progressWeek     = 7
	maxProgressDecks = 20
)

var _ deckops.Learning = agentDecks{}

func (a agentDecks) Progress(
	ctx context.Context, userID uuid.UUID, rawDeck, timezone string,
) (deckops.Progress, error) {
	deckID, err := parseDeck(rawDeck, false)
	if err != nil {
		return deckops.Progress{}, err
	}

	query := reviewusecase.StatsQuery{Days: progressDays, Location: location(timezone)}

	if rawDeck != "" {
		if _, err := a.cards.Decks().Get(ctx, userID, deckID); err != nil {
			return deckops.Progress{}, agentError(err)
		}

		query.DeckID = &deckID
	}

	decks, err := a.cards.Decks().List(ctx, userID)
	if err != nil {
		return deckops.Progress{}, agentError(err)
	}

	progress, err := a.cards.Review().Progress(ctx, userID, query)
	if err != nil {
		return deckops.Progress{}, agentError(err)
	}

	return learningProgress(progress, decks), nil
}

func location(timezone string) *time.Location {
	loc, err := time.LoadLocation(timezone)
	if timezone == "" || err != nil {
		return time.UTC
	}

	return loc
}

func learningProgress(p reviewusecase.Progress, decks []decksdomain.Deck) deckops.Progress {
	names := make(map[uuid.UUID]string, len(decks))
	for _, d := range decks {
		names[d.ID] = d.Name
	}

	out := deckops.Progress{
		ReviewedToday: p.Stats.Today.Reviews, NewToday: p.Stats.Today.NewCards,
		Decks: []deckops.DeckProgress{}, Hard: []deckops.HardCard{},
	}

	for i, day := range p.Stats.Days {
		out.Reviewed30 += day.Reviews
		if i >= len(p.Stats.Days)-progressWeek {
			out.Reviewed7 += day.Reviews
		}

		if day.Reviews > 0 {
			out.ActiveDays30++
		}
	}

	if p.Stats.HasRetention {
		percent := int(math.Round(p.Stats.Retention * 100))
		out.RecallPercent = &percent
	}

	for _, d := range p.Decks {
		out.Cards += d.Cards
		out.New += d.New
		out.Due += d.Due
		out.Learned += d.Retired
		out.Decks = append(out.Decks, deckops.DeckProgress{
			Deck: names[d.DeckID], Cards: d.Cards, New: d.New, Due: d.Due, Learned: d.Retired,
		})
	}

	slices.SortStableFunc(out.Decks, func(a, b deckops.DeckProgress) int { return cmp.Compare(b.Due, a.Due) })

	if len(out.Decks) > maxProgressDecks {
		out.MoreDecks = len(out.Decks) - maxProgressDecks
		out.Decks = out.Decks[:maxProgressDecks]
	}

	for _, c := range p.Hard {
		out.Hard = append(out.Hard, deckops.HardCard{Deck: names[c.DeckID], Question: c.Title, Forgot: c.Lapses})
	}

	return out
}
