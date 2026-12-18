package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/cards/review/domain"
)

func answerStep(
	t *testing.T, repo *postgres.Repository, s domain.Session, before domain.State, had bool, grade domain.Grade, at time.Time,
) domain.Session {
	t.Helper()

	after, err := domain.Review(before, grade, at, domain.Settings{Algorithm: domain.AlgorithmSM2, Retention: domain.DefaultRetention})
	require.NoError(t, err)

	next, step, err := s.Advance(grade, at)
	require.NoError(t, err)

	entry := domain.NewLogEntry(uuid.NewV7(), before, after, grade, domain.AlgorithmSM2)
	step.LogID, step.Before, step.HadState, step.AfterReviewedAt = entry.ID, before, had, after.ReviewedAt
	require.NoError(t, repo.RecordStep(context.Background(), after, entry, next, step))
	next.Version++

	return next
}

func TestSessionRecordUndoAndRevert(t *testing.T) {
	db := newDatabase(t)
	repo := postgres.NewRepository(db)
	ctx := context.Background()
	deck := uuid.NewV7()
	known, fresh, other := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()

	seen := answered(t, owner, known, domain.GradeGood, base.AddDate(0, 0, -3))
	require.NoError(t, record(t, repo, domain.NewState(owner, known), seen, domain.GradeGood))

	s := domain.NewSession(owner, deck, domain.SessionDue, []uuid.UUID{known, fresh, other}, base)
	require.NoError(t, repo.StartSession(ctx, s))

	s = answerStep(t, repo, s, seen, true, domain.GradeGood, base)
	s = answerStep(t, repo, s, domain.NewState(owner, fresh), false, domain.GradeAgain, base.Add(time.Minute))

	found, ok, err := repo.FindSession(ctx, owner, deck)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []uuid.UUID{other, fresh}, found.Cards)
	require.Equal(t, []uuid.UUID{fresh}, found.Repeats)
	require.Equal(t, 2, found.Reviewed)
	require.Equal(t, 2, found.Steps)
	require.Equal(t, s.Version, found.Version)

	stale := found
	stale.Version--
	require.ErrorIs(t, repo.SaveSession(ctx, stale), domain.ErrSessionStale)

	steps, err := repo.Steps(ctx, owner, deck, 1)
	require.NoError(t, err)
	require.Len(t, steps, 1)
	require.Equal(t, fresh, steps[0].CardID)
	require.False(t, steps[0].HadState)

	require.NoError(t, repo.UndoStep(ctx, found.Undo(steps[0], base.Add(2*time.Minute)), steps[0]))

	_, ok, err = repo.Find(ctx, owner, fresh)
	require.NoError(t, err)
	require.False(t, ok)
	require.Zero(t, countLog(t, db, owner, fresh))

	found, _, err = repo.FindSession(ctx, owner, deck)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{fresh, other}, found.Cards)
	require.Equal(t, 1, found.Steps)

	steps, err = repo.Steps(ctx, owner, deck, 100)
	require.NoError(t, err)
	require.Len(t, steps, 1)
	require.True(t, steps[0].HadState)
	require.Equal(t, seen, steps[0].Before)

	require.NoError(t, repo.RevertSession(ctx, owner, deck, steps))

	restored, ok, err := repo.Find(ctx, owner, known)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, seen, restored)
	require.Equal(t, 1, countLog(t, db, owner, known))

	_, ok, err = repo.FindSession(ctx, owner, deck)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestSessionRevertSkipsCardsAnsweredElsewhere(t *testing.T) {
	db := newDatabase(t)
	repo := postgres.NewRepository(db)
	ctx := context.Background()
	deck, card := uuid.NewV7(), uuid.NewV7()

	s := domain.NewSession(owner, deck, domain.SessionRound, []uuid.UUID{card}, base)
	require.NoError(t, repo.StartSession(ctx, s))
	s = answerStep(t, repo, s, domain.NewState(owner, card), false, domain.GradeGood, base)

	later, _, err := repo.Find(ctx, owner, card)
	require.NoError(t, err)

	again := answered(t, owner, card, domain.GradeGood, base.Add(time.Hour))
	require.NoError(t, record(t, repo, later, again, domain.GradeGood))

	steps, err := repo.Steps(ctx, owner, deck, 10)
	require.NoError(t, err)
	require.NoError(t, repo.RevertSession(ctx, owner, deck, steps))

	kept, ok, err := repo.Find(ctx, owner, card)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, again.ReviewedAt, kept.ReviewedAt)
	require.Equal(t, 2, countLog(t, db, owner, card))

	require.NoError(t, repo.StartSession(ctx, s))
	require.NoError(t, repo.DeleteSession(ctx, owner, deck))
	_, ok, err = repo.FindSession(ctx, owner, deck)
	require.NoError(t, err)
	require.False(t, ok)
}
