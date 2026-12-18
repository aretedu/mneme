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

func (f fixture) deck(cards []usecase.Card, states ...domain.State) {
	f.cards.EXPECT().DeckExists(mock.Anything, testUser, testDeck).Return(true, nil)
	f.cards.EXPECT().List(mock.Anything, testUser, &testDeck).Return(cards, nil)
	f.repo.EXPECT().ListByCards(mock.Anything, testUser, mock.Anything).Return(states, nil)
}

func cardIDs(items []usecase.Item) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		out = append(out, item.Card.ID)
	}

	return out
}

func TestSessionResumesOpenSession(t *testing.T) {
	f := newFixture(t)
	a, b, c := newCard("a"), newCard("b"), newCard("c")
	f.deck([]usecase.Card{a, b, c}, stateDueAt(b, testTime.AddDate(0, 0, 5)))

	open := domain.NewSession(testUser, testDeck, domain.SessionRound, []uuid.UUID{c.ID, b.ID}, testTime.AddDate(0, -1, 0))
	open.Reviewed, open.Steps = 1, 1
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()

	view, err := f.svc.Session(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.Equal(t, domain.SessionRound, view.Kind)
	require.Equal(t, []uuid.UUID{c.ID, b.ID}, cardIDs(view.Items))
	require.Equal(t, 1, view.Due)
	require.Equal(t, 1, view.New)
	require.Equal(t, 1, view.Reviewed)
	require.True(t, view.CanUndo)
}

func TestSessionDropsDeletedCardsFromOpenSession(t *testing.T) {
	f := newFixture(t)
	a := newCard("a")
	f.deck([]usecase.Card{a})

	open := domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{uuid.NewV7(), a.ID}, testTime)
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()
	f.repo.EXPECT().SaveSession(mock.Anything, mock.MatchedBy(func(s domain.Session) bool {
		return len(s.Cards) == 1 && s.Cards[0] == a.ID
	})).Return(nil).Once()

	view, err := f.svc.Session(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{a.ID}, cardIDs(view.Items))
}

func TestSessionStartsDueSessionWithDueThenNewCards(t *testing.T) {
	f := newFixture(t)
	newA, due, notYet, newB := newCard("newA"), newCard("due"), newCard("notYet"), newCard("newB")
	f.deck([]usecase.Card{newA, due, notYet, newB},
		stateDueAt(due, testTime.Add(-time.Hour)), stateDueAt(notYet, testTime.AddDate(0, 0, 3)))
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(domain.Session{}, false, nil).Once()
	f.repo.EXPECT().CountIntroduced(mock.Anything, testUser, mock.Anything, mock.Anything).Return(newPerDay-1, nil).Once()
	f.repo.EXPECT().StartSession(mock.Anything, mock.MatchedBy(func(s domain.Session) bool {
		return s.Kind == domain.SessionDue && len(s.Cards) == 2 && s.Cards[0] == due.ID && s.Cards[1] == newA.ID
	})).Return(nil).Once()

	view, err := f.svc.Session(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.Equal(t, 1, view.Due)
	require.Equal(t, 1, view.New)
	require.Equal(t, 1, view.Waiting)
	require.False(t, view.CanUndo)
}

func TestSessionWithNothingDue(t *testing.T) {
	ctx := context.Background()

	t.Run("without a session it stores nothing", func(t *testing.T) {
		f := newFixture(t)
		card := newCard("a")
		f.deck([]usecase.Card{card}, stateDueAt(card, testTime.AddDate(0, 0, 3)))
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(domain.Session{}, false, nil).Once()

		view, err := f.svc.Session(ctx, testUser, testDeck, time.UTC)

		require.NoError(t, err)
		require.Equal(t, domain.SessionDue, view.Kind)
		require.Empty(t, view.Items)
		require.Zero(t, view.Reviewed)
	})

	t.Run("a session finished today stays on the done screen", func(t *testing.T) {
		f := newFixture(t)
		card := newCard("a")
		f.deck([]usecase.Card{card}, stateDueAt(card, testTime.AddDate(0, 0, 3)))

		done := domain.NewSession(testUser, testDeck, domain.SessionDue, nil, testTime.Add(-time.Hour))
		done.Reviewed, done.Steps = 7, 9
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(done, true, nil).Once()

		view, err := f.svc.Session(ctx, testUser, testDeck, time.UTC)

		require.NoError(t, err)
		require.Equal(t, 7, view.Reviewed)
		require.True(t, view.CanUndo)
	})

	t.Run("a session finished on an earlier day is gone", func(t *testing.T) {
		f := newFixture(t)
		card := newCard("a")
		f.deck([]usecase.Card{card}, stateDueAt(card, testTime.AddDate(0, 0, 3)))

		done := domain.NewSession(testUser, testDeck, domain.SessionDue, nil, testTime.AddDate(0, 0, -2))
		done.Reviewed, done.Steps = 7, 9
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(done, true, nil).Once()

		view, err := f.svc.Session(ctx, testUser, testDeck, time.UTC)

		require.NoError(t, err)
		require.Zero(t, view.Reviewed)
		require.False(t, view.CanUndo)
	})
}

func TestSessionUnknownDeck(t *testing.T) {
	f := newFixture(t)
	f.cards.EXPECT().DeckExists(mock.Anything, testUser, testDeck).Return(false, nil).Once()

	_, err := f.svc.Session(context.Background(), testUser, testDeck, time.UTC)

	require.ErrorIs(t, err, domain.ErrDeckNotFound)
}

func TestStartRoundOrdersOldestReviewFirstThenUnseen(t *testing.T) {
	f := newFixture(t)
	recent, unseen, oldest, retired := newCard("recent"), newCard("unseen"), newCard("oldest"), newCard("retired")
	at := func(card usecase.Card, daysAgo int) domain.State {
		s := stateDueAt(card, testTime.AddDate(0, 0, 10))
		s.ReviewedAt = testTime.AddDate(0, 0, -daysAgo)

		return s
	}
	retiredState := at(retired, 40)
	retiredState.RetiredAt = retiredState.ReviewedAt
	f.deck([]usecase.Card{recent, unseen, oldest, retired}, at(recent, 1), at(oldest, 90), retiredState)
	f.repo.EXPECT().StartSession(mock.Anything, mock.MatchedBy(func(s domain.Session) bool {
		want := []uuid.UUID{oldest.ID, retired.ID, recent.ID, unseen.ID}

		return s.Kind == domain.SessionRound && len(s.Cards) == len(want) &&
			s.Cards[0] == want[0] && s.Cards[1] == want[1] && s.Cards[2] == want[2] && s.Cards[3] == want[3]
	})).Return(nil).Once()

	view, err := f.svc.StartRound(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.Equal(t, domain.SessionRound, view.Kind)
	require.Equal(t, 3, view.Due)
	require.Equal(t, 1, view.New)
	require.Zero(t, view.Waiting)
	require.Len(t, view.Items, 3)
}

func TestAnswerInSessionRecordsAnUndoStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	a, b := newCard("a"), newCard("b")
	f.deck([]usecase.Card{a, b})
	open := domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{a.ID, b.ID}, testTime)
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()
	f.cards.EXPECT().Get(mock.Anything, testUser, a.ID).Return(a, nil).Once()
	f.repo.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(domain.Settings{}, false, nil).Once()
	f.repo.EXPECT().Find(mock.Anything, testUser, a.ID).Return(domain.State{}, false, nil).Once()
	f.repo.EXPECT().RecordStep(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, state domain.State, entry domain.LogEntry, s domain.Session, step domain.Step) {
			require.Equal(t, a.ID, state.CardID)
			require.Equal(t, entry.ID, step.LogID)
			require.False(t, step.HadState)
			require.True(t, step.Requeued)
			require.Equal(t, state.ReviewedAt, step.AfterReviewedAt)
			require.Equal(t, []uuid.UUID{b.ID, a.ID}, s.Cards)
		}).Return(nil).Once()

	view, err := f.svc.AnswerInSession(ctx, usecase.SessionAnswer{
		UserID: testUser, DeckID: testDeck, CardID: a.ID, Grade: domain.GradeHard,
	})

	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{b.ID, a.ID}, cardIDs(view.Items))
	require.Equal(t, 1, view.Repeats)
	require.Equal(t, 1, view.Reviewed)
	require.True(t, view.CanUndo)
}

func TestAnswerInSessionConflicts(t *testing.T) {
	ctx := context.Background()

	t.Run("refuses a card that is not the current one", func(t *testing.T) {
		f := newFixture(t)
		a, b := newCard("a"), newCard("b")
		f.deck([]usecase.Card{a, b})
		open := domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{a.ID, b.ID}, testTime)
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()

		_, err := f.svc.AnswerInSession(ctx, usecase.SessionAnswer{
			UserID: testUser, DeckID: testDeck, CardID: b.ID, Grade: domain.GradeGood,
		})

		require.ErrorIs(t, err, domain.ErrNotCurrent)
		require.True(t, usecase.IsSessionConflict(err))
	})

	t.Run("refuses without a session", func(t *testing.T) {
		f := newFixture(t)
		a := newCard("a")
		f.deck([]usecase.Card{a})
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(domain.Session{}, false, nil).Once()

		_, err := f.svc.AnswerInSession(ctx, usecase.SessionAnswer{
			UserID: testUser, DeckID: testDeck, CardID: a.ID, Grade: domain.GradeGood,
		})

		require.ErrorIs(t, err, domain.ErrNoSession)
	})
}

func TestUndo(t *testing.T) {
	ctx := context.Background()

	t.Run("puts the last card back in front", func(t *testing.T) {
		f := newFixture(t)
		a, b := newCard("a"), newCard("b")
		f.deck([]usecase.Card{a, b})
		start := domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{a.ID, b.ID}, testTime)
		open, step, err := start.Advance(domain.GradeGood, testTime)
		require.NoError(t, err)
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()
		f.repo.EXPECT().Steps(mock.Anything, testUser, testDeck, 1).Return([]domain.Step{step}, nil).Once()
		f.repo.EXPECT().UndoStep(mock.Anything, mock.Anything, step).Return(nil).Once()

		view, err := f.svc.Undo(ctx, testUser, testDeck, time.UTC)

		require.NoError(t, err)
		require.Equal(t, []uuid.UUID{a.ID, b.ID}, cardIDs(view.Items))
		require.Zero(t, view.Reviewed)
		require.False(t, view.CanUndo)
	})

	t.Run("with nothing to undo", func(t *testing.T) {
		f := newFixture(t)
		a := newCard("a")
		f.deck([]usecase.Card{a})
		f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).
			Return(domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{a.ID}, testTime), true, nil).Once()

		_, err := f.svc.Undo(ctx, testUser, testDeck, time.UTC)

		require.ErrorIs(t, err, domain.ErrNothingToUndo)
	})
}

func TestRestartRevertsAnswersAndStartsTheSameKind(t *testing.T) {
	f := newFixture(t)
	a, b := newCard("a"), newCard("b")
	f.deck([]usecase.Card{a, b})
	open := domain.NewSession(testUser, testDeck, domain.SessionRound, []uuid.UUID{b.ID}, testTime)
	open.Reviewed, open.Steps = 1, 1
	steps := []domain.Step{{Seq: 1, CardID: a.ID}}
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()
	f.repo.EXPECT().Steps(mock.Anything, testUser, testDeck, mock.Anything).Return(steps, nil).Once()
	f.repo.EXPECT().RevertSession(mock.Anything, testUser, testDeck, steps).Return(nil).Once()
	f.repo.EXPECT().StartSession(mock.Anything, mock.MatchedBy(func(s domain.Session) bool {
		return s.Kind == domain.SessionRound && len(s.Cards) == 2 && s.Reviewed == 0
	})).Return(nil).Once()

	view, err := f.svc.Restart(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.Equal(t, domain.SessionRound, view.Kind)
	require.Equal(t, 2, view.New)
}

func TestShuffleKeepsCards(t *testing.T) {
	f := newFixture(t)
	a, b, c := newCard("a"), newCard("b"), newCard("c")
	f.deck([]usecase.Card{a, b, c})
	open := domain.NewSession(testUser, testDeck, domain.SessionDue, []uuid.UUID{a.ID, b.ID, c.ID}, testTime)
	f.repo.EXPECT().FindSession(mock.Anything, testUser, testDeck).Return(open, true, nil).Once()
	f.repo.EXPECT().SaveSession(mock.Anything, mock.Anything).Return(nil).Once()

	view, err := f.svc.Shuffle(context.Background(), testUser, testDeck, time.UTC)

	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{a.ID, b.ID, c.ID}, cardIDs(view.Items))
}
