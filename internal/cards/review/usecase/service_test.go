package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
	"github.com/aretedu/mneme/internal/cards/review/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	testDeck = uuid.New()
	errBoom  = errors.New("boom")
)

const newPerDay = 3

type fixture struct {
	svc   *usecase.Service
	repo  *mocks.MockRepository
	cards *mocks.MockCards
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	cards := mocks.NewMockCards(t)
	svc := usecase.NewService(repo, cards, func() time.Time { return testTime }, usecase.Options{NewPerDay: newPerDay, Algorithm: domain.AlgorithmSM2})

	return fixture{svc: svc, repo: repo, cards: cards}
}

func newCard(title string) usecase.Card {
	return usecase.Card{ID: uuid.New(), DeckID: testDeck, Title: title, Content: "about " + title}
}

func stateDueAt(card usecase.Card, due time.Time) domain.State {
	state := domain.NewState(testUser, card.ID)
	state.Repetitions = 1
	state.IntervalDays = 1
	state.ReviewedAt = due.AddDate(0, 0, -1)
	state.DueAt = due

	return state
}

func ids(cards ...usecase.Card) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		out = append(out, card.ID)
	}

	return out
}

func itemCards(items []usecase.Item) []usecase.Card {
	out := make([]usecase.Card, 0, len(items))
	for _, item := range items {
		out = append(out, item.Card)
	}

	return out
}

func TestQueueOrdersDueByDateThenNewByCardOrder(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	newA, dueLate, notYet, newB, dueEarly := newCard("newA"), newCard("dueLate"), newCard("notYet"), newCard("newB"), newCard("dueEarly")
	all := []usecase.Card{newA, dueLate, notYet, newB, dueEarly}
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(all, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, ids(all...)).Return([]domain.State{
		stateDueAt(dueLate, testTime),
		stateDueAt(notYet, testTime.Add(time.Second)),
		stateDueAt(dueEarly, testTime.Add(-time.Hour)),
	}, nil).Once()
	f.repo.EXPECT().CountIntroduced(mock.Anything, testUser, ids(all...), testTime.Truncate(24*time.Hour)).Return(0, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 10})

	require.NoError(t, err)
	require.Equal(t, 2, queue.Due)
	require.Equal(t, 2, queue.New)
	require.Equal(t, 2, queue.NewTotal)
	require.Equal(t, []usecase.Card{dueEarly, dueLate, newA, newB}, itemCards(queue.Items))
	require.True(t, queue.Items[2].State.IsNew())
	require.Equal(t, domain.InitialEase, queue.Items[2].State.Ease)
	require.Equal(t, newA.ID, queue.Items[2].State.CardID)
}

func TestQueueRespectsLimitButCountsEverything(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	due, fresh := newCard("due"), newCard("fresh")
	f.cards.EXPECT().List(mock.Anything, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{fresh, due}, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return([]domain.State{stateDueAt(due, testTime)}, nil).Once()
	f.repo.EXPECT().CountIntroduced(mock.Anything, testUser, mock.Anything, mock.Anything).Return(0, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 1})

	require.NoError(t, err)
	require.Equal(t, []usecase.Card{due}, itemCards(queue.Items))
	require.Equal(t, 1, queue.Due)
	require.Equal(t, 1, queue.New)
}

func TestQueueWithoutCardsSkipsRepository(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(nil, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 5})

	require.NoError(t, err)
	require.NotNil(t, queue.Items)
	require.Empty(t, queue.Items)
	f.repo.AssertNotCalled(t, "ListByCards", mock.Anything, mock.Anything, mock.Anything)
}

func TestQueueRejectsNonPositiveLimit(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Queue(context.Background(), testUser, usecase.QueueQuery{Limit: 0})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.EqualError(t, err, "limit must be positive")
}

func TestQueueFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("cards", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().List(mock.Anything, testUser, (*uuid.UUID)(nil)).Return(nil, errBoom).Once()

		_, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 5})

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("states", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().List(mock.Anything, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{newCard("a")}, nil).Once()
		f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return(nil, errBoom).Once()

		_, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 5})

		require.ErrorIs(t, err, errBoom)
	})
}

func TestAnswerNewCardCreatesState(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	card := newCard("a")

	var (
		saved  domain.State
		logged domain.LogEntry
	)
	f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, nil).Once()
	f.repo.EXPECT().Record(mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, state domain.State, entry domain.LogEntry) {
			saved = state
			logged = entry
		}).
		Return(nil).Once()

	state, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

	require.NoError(t, err)
	require.Equal(t, saved, state)
	require.NotEqual(t, uuid.Nil(), logged.ID)
	require.Equal(t, domain.NewLogEntry(logged.ID, domain.NewState(testUser, card.ID), state, domain.GradeGood, domain.AlgorithmSM2), logged)
	require.Equal(t, testUser, state.UserID)
	require.Equal(t, card.ID, state.CardID)
	require.Equal(t, 1, state.Repetitions)
	require.Equal(t, testTime, state.ReviewedAt)
	require.Equal(t, testTime.AddDate(0, 0, 1), state.DueAt)
}

func TestAnswerAdvancesExistingState(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	card := newCard("a")
	existing := stateDueAt(card, testTime)
	f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(existing, true, nil).Once()
	f.repo.EXPECT().Record(mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, _ domain.State, entry domain.LogEntry) {
			require.False(t, entry.WasNew)
			require.Equal(t, 1, entry.PreviousIntervalDays)
			require.Equal(t, 6, entry.IntervalDays)
		}).
		Return(nil).Once()

	state, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

	require.NoError(t, err)
	require.Equal(t, 2, state.Repetitions)
	require.Equal(t, 6, state.IntervalDays)
}

func TestAnswerUnknownCard(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	id := uuid.New()
	f.cards.EXPECT().Get(mock.Anything, testUser, id).Return(usecase.Card{}, domain.ErrCardNotFound).Once()

	_, err := f.svc.Answer(ctx, testUser, id, domain.GradeGood)

	require.ErrorIs(t, err, domain.ErrCardNotFound)
	f.repo.AssertNotCalled(t, "Record", mock.Anything, mock.Anything, mock.Anything)
}

func TestAnswerInvalidGradeIsNotStored(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	card := newCard("a")
	f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, nil).Once()

	_, err := f.svc.Answer(ctx, testUser, card.ID, domain.Grade(9))

	require.ErrorIs(t, err, domain.ErrInvalid)
	f.repo.AssertNotCalled(t, "Record", mock.Anything, mock.Anything, mock.Anything)
}

func TestAnswerRepositoryFailures(t *testing.T) {
	ctx := context.Background()
	card := newCard("a")

	t.Run("find", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
		f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, errBoom).Once()

		_, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("record", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
		f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, nil).Once()
		f.repo.EXPECT().Record(mock.Anything, mock.Anything, mock.Anything).Return(errBoom).Once()

		_, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

		require.ErrorIs(t, err, errBoom)
	})
}

func TestForget(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes states", func(t *testing.T) {
		f := newFixture(t)
		cardIDs := []uuid.UUID{uuid.New(), uuid.New()}
		f.repo.EXPECT().DeleteByCards(mock.Anything, testUser, cardIDs).Return(nil).Once()

		require.NoError(t, f.svc.Forget(ctx, testUser, cardIDs))
	})

	t.Run("nothing to delete", func(t *testing.T) {
		f := newFixture(t)

		require.NoError(t, f.svc.Forget(ctx, testUser, nil))
	})

	t.Run("repository failure", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().DeleteByCards(mock.Anything, testUser, mock.Anything).Return(errBoom).Once()

		require.ErrorIs(t, f.svc.Forget(ctx, testUser, []uuid.UUID{uuid.New()}), errBoom)
	})
}

func TestQueueLimitsNewCardsPerDay(t *testing.T) {
	ctx := context.Background()
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)
	tests := []struct {
		name       string
		introduced int
		wantNew    int
	}{
		{name: "nothing introduced yet", introduced: 0, wantNew: 3},
		{name: "some introduced", introduced: 2, wantNew: 1},
		{name: "limit reached", introduced: 3, wantNew: 0},
		{name: "over the limit", introduced: 5, wantNew: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			all := []usecase.Card{newCard("a"), newCard("b"), newCard("c"), newCard("d"), newCard("e")}
			f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(all, nil).Once()
			f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return(nil, nil).Once()
			startOfKyivDay := time.Date(2026, 11, 3, 0, 0, 0, 0, kyiv)
			f.repo.EXPECT().CountIntroduced(mock.Anything, testUser, ids(all...), mock.MatchedBy(startOfKyivDay.Equal)).
				Return(tt.introduced, nil).Once()

			queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 10, Location: kyiv})

			require.NoError(t, err)
			require.Equal(t, tt.wantNew, queue.New)
			require.Equal(t, 5, queue.NewTotal)
			require.Equal(t, all[:tt.wantNew], itemCards(queue.Items))
		})
	}
}

func TestQueueWithoutNewCardsSkipsIntroducedCount(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	due := newCard("due")
	f.cards.EXPECT().List(mock.Anything, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{due}, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return([]domain.State{stateDueAt(due, testTime)}, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 10})

	require.NoError(t, err)
	require.Equal(t, 1, queue.Due)
}

func TestQueueIntroducedCountFailure(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.cards.EXPECT().List(mock.Anything, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{newCard("a")}, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return(nil, nil).Once()
	f.repo.EXPECT().CountIntroduced(mock.Anything, testUser, mock.Anything, mock.Anything).Return(0, errBoom).Once()

	_, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 10})

	require.ErrorIs(t, err, errBoom)
}

func TestStatsFillsMissingDays(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	day := func(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }
	f.repo.EXPECT().Daily(mock.Anything, testUser, []uuid.UUID(nil), day(1), time.UTC).Return([]domain.DayStats{
		{Day: day(1), Reviews: 4, Again: 1, NewCards: 2, MatureReviews: 2, MatureAgain: 1},
		{Day: day(3), Reviews: 3, MatureReviews: 3},
	}, nil).Once()

	stats, err := f.svc.Stats(ctx, testUser, usecase.StatsQuery{Days: 3})

	require.NoError(t, err)
	require.Equal(t, []domain.DayStats{
		{Day: day(1), Reviews: 4, Again: 1, NewCards: 2, MatureReviews: 2, MatureAgain: 1},
		{Day: day(2)},
		{Day: day(3), Reviews: 3, MatureReviews: 3},
	}, stats.Days)
	require.Equal(t, stats.Days[2], stats.Today)
	require.True(t, stats.HasRetention)
	require.InDelta(t, 0.8, stats.Retention, 1e-9)
}

func TestStatsUsesTimezoneAndDeckCards(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)
	cards := []usecase.Card{newCard("a"), newCard("b")}
	since := time.Date(2026, 10, 28, 0, 0, 0, 0, kyiv)
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(cards, nil).Once()
	f.repo.EXPECT().Daily(mock.Anything, testUser, ids(cards...), mock.MatchedBy(since.Equal), kyiv).Return(nil, nil).Once()

	stats, err := f.svc.Stats(ctx, testUser, usecase.StatsQuery{DeckID: &testDeck, Days: 7, Location: kyiv})

	require.NoError(t, err)
	require.Len(t, stats.Days, 7)
	require.True(t, time.Date(2026, 11, 3, 0, 0, 0, 0, kyiv).Equal(stats.Today.Day))
	require.False(t, stats.HasRetention)
}

func TestStatsFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("days", func(t *testing.T) {
		_, err := newFixture(t).svc.Stats(ctx, testUser, usecase.StatsQuery{Days: 0})

		require.ErrorIs(t, err, domain.ErrInvalid)
	})

	t.Run("cards", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(nil, errBoom).Once()

		_, err := f.svc.Stats(ctx, testUser, usecase.StatsQuery{DeckID: &testDeck, Days: 1})

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("repository", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().Daily(mock.Anything, testUser, mock.Anything, mock.Anything, mock.Anything).Return(nil, errBoom).Once()

		_, err := f.svc.Stats(ctx, testUser, usecase.StatsQuery{Days: 1})

		require.ErrorIs(t, err, errBoom)
	})
}

func TestQueueSkipsRetiredCards(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	due, retired := newCard("due"), newCard("retired")
	retiredState := stateDueAt(retired, testTime.Add(-time.Hour))
	retiredState.RetiredAt = testTime.AddDate(0, 0, -5)
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return([]usecase.Card{due, retired}, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return([]domain.State{stateDueAt(due, testTime), retiredState}, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 10})

	require.NoError(t, err)
	require.Equal(t, []usecase.Card{due}, itemCards(queue.Items))
	require.Equal(t, 1, queue.Retired)
}

func TestQueueRecallsLongUnseenRetiredCardsUpToDailyLimit(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewMockRepository(t)
	cards := mocks.NewMockCards(t)
	svc := usecase.NewService(repo, cards, func() time.Time { return testTime }, usecase.Options{
		NewPerDay: newPerDay, RecallsPerDay: 2, RecallAfter: 30 * 24 * time.Hour, Algorithm: domain.AlgorithmSM2,
	})
	due, recent, older, oldest, oldestTwin, checked := newCard("due"), newCard("recent"), newCard("older"),
		newCard("oldest"), newCard("oldestTwin"), newCard("checked")
	retired := func(card usecase.Card, retiredDaysAgo int, reviewed time.Time) domain.State {
		s := stateDueAt(card, testTime.AddDate(0, 0, 30))
		s.RetiredAt = testTime.AddDate(0, 0, -retiredDaysAgo)
		s.ReviewedAt = reviewed

		return s
	}
	cards.EXPECT().List(mock.Anything, testUser, &testDeck).
		Return([]usecase.Card{due, recent, older, oldest, oldestTwin, checked}, nil).Once()
	repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return([]domain.State{
		stateDueAt(due, testTime),
		retired(recent, 10, testTime.AddDate(0, 0, -10)),
		retired(older, 60, testTime.AddDate(0, 0, -45)),
		retired(oldest, 90, testTime.AddDate(0, 0, -90)),
		retired(oldestTwin, 80, testTime.AddDate(0, 0, -80)),
		retired(checked, 70, testTime.Add(-time.Hour)),
	}, nil).Once()

	queue, err := svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 10})

	require.NoError(t, err)
	require.Equal(t, []usecase.Card{due, oldest}, itemCards(queue.Items))
	require.Equal(t, 2, queue.Due)
	require.Equal(t, 5, queue.Retired)
}

func TestAnswerUsesDeckSettings(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	card := newCard("a")
	f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).
		Return(domain.Settings{Algorithm: domain.AlgorithmLeitner, RetireAfter: 1, Retention: 0.9}, true, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, nil).Once()
	f.repo.EXPECT().Record(mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, _ domain.State, entry domain.LogEntry) {
			require.Equal(t, domain.AlgorithmLeitner, entry.Algorithm)
		}).
		Return(nil).Once()

	state, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

	require.NoError(t, err)
	require.True(t, state.IsRetired())
	require.Equal(t, 1, state.IntervalDays)
}

func TestSettingsFallBackToDefaults(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()

	got, err := f.svc.Settings(context.Background(), testUser, testDeck)

	require.NoError(t, err)
	require.False(t, got.Custom)
	require.Equal(t, domain.AlgorithmAuto, got.Settings.Algorithm)
	require.Equal(t, domain.AlgorithmSM2, got.Effective)
	require.Equal(t, domain.DefaultRetention, got.Settings.Retention)
}

func TestSaveSettings(t *testing.T) {
	ctx := context.Background()
	want := domain.Settings{Algorithm: domain.AlgorithmAuto, RetireAfter: 3, Retention: 0.85}

	t.Run("stores", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().DeckExists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.repo.EXPECT().SaveSettings(mock.Anything, testUser, testDeck, want, testTime).Return(nil).Once()

		got, err := f.svc.SaveSettings(ctx, testUser, testDeck, want)

		require.NoError(t, err)
		require.True(t, got.Custom)
		require.Equal(t, domain.AlgorithmSM2, got.Effective)
	})

	t.Run("unknown deck", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().DeckExists(mock.Anything, testUser, testDeck).Return(false, nil).Once()

		_, err := f.svc.SaveSettings(ctx, testUser, testDeck, want)

		require.ErrorIs(t, err, domain.ErrDeckNotFound)
	})

	t.Run("invalid", func(t *testing.T) {
		f := newFixture(t)

		_, err := f.svc.SaveSettings(ctx, testUser, testDeck, domain.Settings{Algorithm: domain.AlgorithmFSRS, Retention: 2})

		require.ErrorIs(t, err, domain.ErrInvalid)
	})
}

func TestRestore(t *testing.T) {
	f := newFixture(t)
	card := newCard("a")
	f.cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Restore(mock.Anything, testUser, card.ID).Return(true, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(stateDueAt(card, testTime), true, nil).Once()

	state, err := f.svc.Restore(context.Background(), testUser, card.ID)

	require.NoError(t, err)
	require.False(t, state.IsRetired())
}

func TestStatesOfDeck(t *testing.T) {
	f := newFixture(t)
	card := newCard("a")
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return([]usecase.Card{card}, nil).Once()
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, ids(card)).Return([]domain.State{stateDueAt(card, testTime)}, nil).Once()

	states, err := f.svc.States(context.Background(), testUser, &testDeck)

	require.NoError(t, err)
	require.Len(t, states, 1)
}
