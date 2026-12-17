package usecase_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
)

func TestProgressCountsCardsPerDeckAndFindsHardOnes(t *testing.T) {
	f := newFixture(t)
	due, later, fresh, retired := newCard("due"), newCard("later"), newCard("fresh"), newCard("retired")
	other := newCard("other")
	other.DeckID = uuid.New()

	dueState := stateDueAt(due, testTime.Add(-time.Hour))
	dueState.Lapses = 2
	laterState := stateDueAt(later, testTime.AddDate(0, 0, 3))
	laterState.Lapses = 5
	retiredState := stateDueAt(retired, testTime.Add(-time.Hour))
	retiredState.RetiredAt = testTime.Add(-time.Minute)
	retiredState.Lapses = 9

	var all *uuid.UUID

	list := []usecase.Card{due, later, fresh, retired, other}
	f.cards.EXPECT().List(mock.Anything, testUser, all).Return(list, nil)
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, ids(list...)).
		Return([]domain.State{dueState, laterState, retiredState}, nil)
	f.repo.EXPECT().Daily(mock.Anything, testUser, []uuid.UUID(nil), mock.Anything, time.UTC).
		Return([]domain.DayStats{{Day: testTime, Reviews: 7, MatureReviews: 4, MatureAgain: 1}}, nil)

	got, err := f.svc.Progress(context.Background(), testUser, usecase.StatsQuery{Days: 30})
	require.NoError(t, err)
	require.Equal(t, []usecase.DeckProgress{
		{DeckID: testDeck, Cards: 4, New: 1, Due: 1, Retired: 1},
		{DeckID: other.DeckID, Cards: 1, New: 1},
	}, got.Decks)
	require.Equal(t, []usecase.HardCard{
		{DeckID: testDeck, Title: "later", Lapses: 5}, {DeckID: testDeck, Title: "due", Lapses: 2},
	}, got.Hard)
	require.Equal(t, 7, got.Stats.Today.Reviews)
	require.InDelta(t, 0.75, got.Stats.Retention, 0.001)
}

func TestProgressWithoutCardsIsEmpty(t *testing.T) {
	f := newFixture(t)

	var all *uuid.UUID

	f.cards.EXPECT().List(mock.Anything, testUser, all).Return(nil, nil)
	f.repo.EXPECT().Daily(mock.Anything, testUser, []uuid.UUID(nil), mock.Anything, time.UTC).Return(nil, nil)

	got, err := f.svc.Progress(context.Background(), testUser, usecase.StatsQuery{Days: 30})
	require.NoError(t, err)
	require.Empty(t, got.Decks)
	require.Empty(t, got.Hard)
	require.False(t, got.Stats.HasRetention)
}
