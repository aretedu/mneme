package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
)

func sessionOf(n int) (domain.Session, []uuid.UUID) {
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = uuid.NewV7()
	}

	return domain.NewSession(uuid.NewV7(), uuid.NewV7(), domain.SessionDue, ids, now), ids
}

func TestSessionAdvanceRepeatsAgainAndHardAFewCardsLater(t *testing.T) {
	s, ids := sessionOf(5)

	s, step, err := s.Advance(domain.GradeAgain, now)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{ids[1], ids[2], ids[3], ids[0], ids[4]}, s.Cards)
	require.Equal(t, []uuid.UUID{ids[0]}, s.Repeats)
	require.Equal(t, 1, s.Reviewed)
	require.Equal(t, domain.Step{Seq: 1, CardID: ids[0], Requeued: true, Repeats: []uuid.UUID{}, Reviewed: 0}, step)

	s, _, err = s.Advance(domain.GradeGood, now)
	require.NoError(t, err)
	s, _, err = s.Advance(domain.GradeGood, now)
	require.NoError(t, err)
	s, _, err = s.Advance(domain.GradeHard, now)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{ids[0], ids[4], ids[3]}, s.Cards)
	require.Equal(t, []uuid.UUID{ids[0], ids[3]}, s.Repeats)

	s, _, err = s.Advance(domain.GradeGood, now)
	require.NoError(t, err)
	require.Equal(t, 4, s.Reviewed)
	require.Equal(t, []uuid.UUID{ids[3]}, s.Repeats)
	require.Equal(t, 5, s.Steps)
}

func TestSessionAdvanceOnFinishedSession(t *testing.T) {
	s, _ := sessionOf(0)

	_, _, err := s.Advance(domain.GradeGood, now)
	require.ErrorIs(t, err, domain.ErrNoSession)
	require.True(t, s.Finished())
}

func TestSessionUndoRestoresOrderCountersAndRepeats(t *testing.T) {
	start, ids := sessionOf(4)

	s := start

	var steps []domain.Step

	for _, grade := range []domain.Grade{domain.GradeHard, domain.GradeGood, domain.GradeAgain} {
		var step domain.Step

		var err error

		s, step, err = s.Advance(grade, now)
		require.NoError(t, err)

		steps = append(steps, step)
	}

	s = s.Shuffle(func(n int, swap func(i, j int)) { swap(0, n-1) }, now)

	for i := len(steps) - 1; i >= 0; i-- {
		s = s.Undo(steps[i], now)
	}

	require.Equal(t, ids[0], s.Cards[0])
	require.ElementsMatch(t, ids, s.Cards)
	require.Empty(t, s.Repeats)
	require.Zero(t, s.Reviewed)
	require.Zero(t, s.Steps)
}

func TestSessionKeepDropsMissingCards(t *testing.T) {
	s, ids := sessionOf(3)
	s, _, err := s.Advance(domain.GradeAgain, now)
	require.NoError(t, err)

	kept, changed := s.Keep(func(id uuid.UUID) bool { return id != ids[0] })
	require.True(t, changed)
	require.Equal(t, []uuid.UUID{ids[1], ids[2]}, kept.Cards)
	require.Empty(t, kept.Repeats)

	_, changed = kept.Keep(func(uuid.UUID) bool { return true })
	require.False(t, changed)
}

func TestStepRevertibleOnlyWhenStateIsUnchanged(t *testing.T) {
	step := domain.Step{AfterReviewedAt: now}
	state := domain.State{ReviewedAt: now}

	require.True(t, step.Revertible(state, true))
	require.False(t, step.Revertible(state, false))

	state.ReviewedAt = now.Add(time.Minute)
	require.False(t, step.Revertible(state, true))
}
