package domain_test

import (
	"math"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/review/domain"
)

func settings(a domain.Algorithm, retireAfter int) domain.Settings {
	return domain.Settings{Algorithm: a, RetireAfter: retireAfter, Retention: domain.DefaultRetention}
}

func run(t *testing.T, s domain.Settings, grades ...domain.Grade) []domain.State {
	t.Helper()
	state := domain.NewState(uuid.New(), uuid.New())
	at := now

	out := make([]domain.State, 0, len(grades))
	for _, g := range grades {
		next, err := domain.Review(state, g, at, s)
		require.NoError(t, err)
		out = append(out, next)
		state = next
		at = next.DueAt
	}

	return out
}

func intervals(states []domain.State) []int {
	out := make([]int, 0, len(states))
	for _, s := range states {
		out = append(out, s.IntervalDays)
	}

	return out
}

func TestFSRSNewCardUsesInitialStability(t *testing.T) {
	for grade, want := range map[domain.Grade]int{domain.GradeHard: 1, domain.GradeGood: 3, domain.GradeEasy: 16} {
		states := run(t, settings(domain.AlgorithmFSRS, 0), grade)

		require.Equal(t, want, states[0].IntervalDays, grade.String())
		require.InDelta(t, domain.FSRSDefaultWeights[grade-1], states[0].Stability, 1e-9)
		require.GreaterOrEqual(t, states[0].Difficulty, 1.0)
		require.LessOrEqual(t, states[0].Difficulty, 10.0)
	}
}

func TestFSRSGoodOnTimeKeepsGrowing(t *testing.T) {
	states := run(t, settings(domain.AlgorithmFSRS, 0), domain.GradeGood, domain.GradeGood, domain.GradeGood, domain.GradeGood, domain.GradeGood)

	got := intervals(states)
	for i := 1; i < len(got); i++ {
		require.Greater(t, got[i], got[i-1], "intervals %v", got)
	}

	require.Equal(t, 3, got[0])
}

func TestFSRSIntervalMatchesStabilityAtNinetyPercent(t *testing.T) {
	f := domain.NewFSRS(0.9)

	require.Equal(t, 10, f.Interval(10))
	require.InDelta(t, 0.9, f.Retrievability(10, 10), 1e-9)
	require.Less(t, domain.NewFSRS(0.95).Interval(10), domain.NewFSRS(0.8).Interval(10))
}

func TestFSRSLapseShrinksStability(t *testing.T) {
	states := run(t, settings(domain.AlgorithmFSRS, 0), domain.GradeGood, domain.GradeGood, domain.GradeAgain)
	before, after := states[1], states[2]

	require.Less(t, after.Stability, before.Stability)
	require.Greater(t, after.Difficulty, before.Difficulty)
	require.Equal(t, 1, after.Lapses)
	require.Equal(t, 0, after.IntervalDays)
	require.Equal(t, before.DueAt.Add(domain.RelearnDelay), after.DueAt)
}

func TestFSRSTakesOverSM2State(t *testing.T) {
	state := reviewed(4, 20, 2.5)

	next, err := domain.Review(state, domain.GradeGood, now, settings(domain.AlgorithmFSRS, 0))

	require.NoError(t, err)
	require.Greater(t, next.Stability, 20.0)
	require.InDelta(t, 5, next.Difficulty, 0.5)
	require.Greater(t, next.IntervalDays, 20)
	require.False(t, math.IsNaN(next.Stability))
}

func TestFSRSSameDayReviewUsesShortTermStability(t *testing.T) {
	first := run(t, settings(domain.AlgorithmFSRS, 0), domain.GradeAgain)[0]

	next, err := domain.Review(first, domain.GradeGood, first.DueAt, settings(domain.AlgorithmFSRS, 0))

	require.NoError(t, err)
	require.Greater(t, next.Stability, first.Stability)
	require.GreaterOrEqual(t, next.IntervalDays, 1)
}

func TestLeitnerMovesBetweenBoxes(t *testing.T) {
	states := run(t, settings(domain.AlgorithmLeitner, 0),
		domain.GradeGood, domain.GradeGood, domain.GradeHard, domain.GradeEasy, domain.GradeAgain, domain.GradeGood)

	require.Equal(t, []int{1, 3, 3, 14, 0, 1}, intervals(states))
	require.Equal(t, 1, states[4].Lapses)
}

func TestLeitnerTopBoxIsCapped(t *testing.T) {
	grades := make([]domain.Grade, 12)
	for i := range grades {
		grades[i] = domain.GradeEasy
	}

	states := run(t, settings(domain.AlgorithmLeitner, 0), grades...)

	require.Equal(t, domain.LeitnerBoxes[len(domain.LeitnerBoxes)-1], states[len(states)-1].IntervalDays)
}

func TestReviewCountsEveryAnswer(t *testing.T) {
	states := run(t, settings(domain.AlgorithmSM2, 0), domain.GradeGood, domain.GradeAgain, domain.GradeHard, domain.GradeGood)

	require.Equal(t, 4, states[3].Reviews)
	require.Equal(t, []int{1, 0, 0, 1}, []int{states[0].Streak, states[1].Streak, states[2].Streak, states[3].Streak})
}

func TestRetireAfterConsecutiveKnown(t *testing.T) {
	for _, a := range domain.Algorithms {
		t.Run(string(a), func(t *testing.T) {
			states := run(t, settings(a, 3), domain.GradeGood, domain.GradeAgain, domain.GradeGood, domain.GradeEasy, domain.GradeGood)

			require.False(t, states[3].IsRetired())
			require.True(t, states[4].IsRetired())
			require.Equal(t, states[4].ReviewedAt, states[4].RetiredAt)
			require.False(t, states[4].IsDue(states[4].DueAt.AddDate(1, 0, 0)))
		})
	}
}

func TestRetireNeverWhenDisabled(t *testing.T) {
	states := run(t, settings(domain.AlgorithmFSRS, 0), domain.GradeGood, domain.GradeGood, domain.GradeGood)

	require.False(t, states[2].IsRetired())
}

func TestAgainBringsRetiredCardBack(t *testing.T) {
	retired := run(t, settings(domain.AlgorithmSM2, 1), domain.GradeGood)[0]
	require.True(t, retired.IsRetired())

	kept, err := domain.Review(retired, domain.GradeGood, now.AddDate(0, 3, 0), settings(domain.AlgorithmSM2, 1))
	require.NoError(t, err)
	require.True(t, kept.IsRetired())
	require.Equal(t, retired.RetiredAt, kept.RetiredAt)

	back, err := domain.Review(kept, domain.GradeAgain, now.AddDate(0, 3, 1), settings(domain.AlgorithmSM2, 1))
	require.NoError(t, err)
	require.False(t, back.IsRetired())
	require.Zero(t, back.Streak)
}

func TestRestored(t *testing.T) {
	retired := run(t, settings(domain.AlgorithmSM2, 1), domain.GradeGood)[0]

	restored := retired.Restored()

	require.False(t, restored.IsRetired())
	require.Zero(t, restored.Streak)
	require.Equal(t, retired.IntervalDays, restored.IntervalDays)
}

func TestReviewRejectsInvalidSettings(t *testing.T) {
	state := domain.NewState(uuid.New(), uuid.New())

	for name, s := range map[string]domain.Settings{
		"algorithm":    {Algorithm: "anki", Retention: 0.9},
		"retention":    {Algorithm: domain.AlgorithmFSRS, Retention: 0.99},
		"retire after": {Algorithm: domain.AlgorithmFSRS, Retention: 0.9, RetireAfter: -1},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.Review(state, domain.GradeGood, now, s)

			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestSettingsResolveAuto(t *testing.T) {
	require.Equal(t, domain.AlgorithmLeitner, settings(domain.AlgorithmAuto, 0).Resolve(domain.AlgorithmLeitner).Algorithm)
	require.Equal(t, domain.AlgorithmSM2, settings(domain.AlgorithmSM2, 0).Resolve(domain.AlgorithmLeitner).Algorithm)
	require.IsType(t, domain.FSRS{}, settings(domain.AlgorithmFSRS, 0).Scheduler())
	require.IsType(t, domain.SM2{}, settings(domain.AlgorithmSM2, 0).Scheduler())
	require.IsType(t, domain.Leitner{}, settings(domain.AlgorithmLeitner, 0).Scheduler())
}

func TestParseAlgorithm(t *testing.T) {
	for _, raw := range []string{"auto", "sm2", "fsrs", "leitner"} {
		a, err := domain.ParseAlgorithm(raw)
		require.NoError(t, err)
		require.Equal(t, domain.Algorithm(raw), a)
	}

	_, err := domain.ParseAlgorithm("SM2")
	require.ErrorIs(t, err, domain.ErrInvalid)
}
