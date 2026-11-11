package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/review/domain"
	"github.com/dev/anki/internal/review/usecase"
	"github.com/dev/anki/internal/review/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	testDeck = uuid.New()
	errBoom  = errors.New("boom")
)

type fixture struct {
	svc   *usecase.Service
	repo  *mocks.MockRepository
	cards *mocks.MockCards
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	cards := mocks.NewMockCards(t)
	svc := usecase.NewService(repo, cards, func() time.Time { return testTime })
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
	f.cards.EXPECT().List(ctx, testUser, &testDeck).Return(all, nil).Once()
	f.repo.EXPECT().ListByCards(ctx, testUser, ids(all...)).Return([]domain.State{
		stateDueAt(dueLate, testTime),
		stateDueAt(notYet, testTime.Add(time.Second)),
		stateDueAt(dueEarly, testTime.Add(-time.Hour)),
	}, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 10})

	require.NoError(t, err)
	require.Equal(t, 2, queue.Due)
	require.Equal(t, 2, queue.New)
	require.Equal(t, []usecase.Card{dueEarly, dueLate, newA, newB}, itemCards(queue.Items))
	require.True(t, queue.Items[2].State.IsNew())
	require.Equal(t, domain.InitialEase, queue.Items[2].State.Ease)
	require.Equal(t, newA.ID, queue.Items[2].State.CardID)
}

func TestQueueRespectsLimitButCountsEverything(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	due, fresh := newCard("due"), newCard("fresh")
	f.cards.EXPECT().List(ctx, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{fresh, due}, nil).Once()
	f.repo.EXPECT().ListByCards(ctx, testUser, mock.Anything).Return([]domain.State{stateDueAt(due, testTime)}, nil).Once()

	queue, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 1})

	require.NoError(t, err)
	require.Equal(t, []usecase.Card{due}, itemCards(queue.Items))
	require.Equal(t, 1, queue.Due)
	require.Equal(t, 1, queue.New)
}

func TestQueueWithoutCardsSkipsRepository(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.cards.EXPECT().List(ctx, testUser, &testDeck).Return(nil, nil).Once()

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
		f.cards.EXPECT().List(ctx, testUser, (*uuid.UUID)(nil)).Return(nil, errBoom).Once()

		_, err := f.svc.Queue(ctx, testUser, usecase.QueueQuery{Limit: 5})

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("states", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().List(ctx, testUser, (*uuid.UUID)(nil)).Return([]usecase.Card{newCard("a")}, nil).Once()
		f.repo.EXPECT().ListByCards(ctx, testUser, mock.Anything).Return(nil, errBoom).Once()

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
	f.cards.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Find(ctx, testUser, card.ID).Return(domain.State{}, false, nil).Once()
	f.repo.EXPECT().Record(ctx, mock.Anything, mock.Anything).
		Run(func(_ context.Context, state domain.State, entry domain.LogEntry) {
			saved = state
			logged = entry
		}).
		Return(nil).Once()

	state, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

	require.NoError(t, err)
	require.Equal(t, saved, state)
	require.NotEqual(t, uuid.Nil(), logged.ID)
	require.Equal(t, domain.NewLogEntry(logged.ID, domain.NewState(testUser, card.ID), state, domain.GradeGood), logged)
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
	f.cards.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Find(ctx, testUser, card.ID).Return(existing, true, nil).Once()
	f.repo.EXPECT().Record(ctx, mock.Anything, mock.Anything).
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
	f.cards.EXPECT().Get(ctx, testUser, id).Return(usecase.Card{}, domain.ErrCardNotFound).Once()

	_, err := f.svc.Answer(ctx, testUser, id, domain.GradeGood)

	require.ErrorIs(t, err, domain.ErrCardNotFound)
	f.repo.AssertNotCalled(t, "Record", mock.Anything, mock.Anything, mock.Anything)
}

func TestAnswerInvalidGradeIsNotStored(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	card := newCard("a")
	f.cards.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()
	f.repo.EXPECT().Find(ctx, testUser, card.ID).Return(domain.State{}, false, nil).Once()

	_, err := f.svc.Answer(ctx, testUser, card.ID, domain.Grade(9))

	require.ErrorIs(t, err, domain.ErrInvalid)
	f.repo.AssertNotCalled(t, "Record", mock.Anything, mock.Anything, mock.Anything)
}

func TestAnswerRepositoryFailures(t *testing.T) {
	ctx := context.Background()
	card := newCard("a")

	t.Run("find", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().Find(ctx, testUser, card.ID).Return(domain.State{}, false, errBoom).Once()

		_, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("record", func(t *testing.T) {
		f := newFixture(t)
		f.cards.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().Find(ctx, testUser, card.ID).Return(domain.State{}, false, nil).Once()
		f.repo.EXPECT().Record(ctx, mock.Anything, mock.Anything).Return(errBoom).Once()

		_, err := f.svc.Answer(ctx, testUser, card.ID, domain.GradeGood)

		require.ErrorIs(t, err, errBoom)
	})
}

func TestForget(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes states", func(t *testing.T) {
		f := newFixture(t)
		cardIDs := []uuid.UUID{uuid.New(), uuid.New()}
		f.repo.EXPECT().DeleteByCards(ctx, testUser, cardIDs).Return(nil).Once()

		require.NoError(t, f.svc.Forget(ctx, testUser, cardIDs))
	})

	t.Run("nothing to delete", func(t *testing.T) {
		f := newFixture(t)

		require.NoError(t, f.svc.Forget(ctx, testUser, nil))
	})

	t.Run("repository failure", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().DeleteByCards(ctx, testUser, mock.Anything).Return(errBoom).Once()

		require.ErrorIs(t, f.svc.Forget(ctx, testUser, []uuid.UUID{uuid.New()}), errBoom)
	})
}
