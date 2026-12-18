package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
)

var now = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

func days(n int) time.Time {
	return now.AddDate(0, 0, n)
}

func reviewed(reps, interval int, ease float64) domain.State {
	state := domain.NewState(uuid.New(), uuid.New())
	state.Repetitions = reps
	state.IntervalDays = interval
	state.Ease = ease
	state.ReviewedAt = now.AddDate(0, 0, -interval)
	state.DueAt = now

	return state
}

func TestNewState(t *testing.T) {
	userID, cardID := uuid.New(), uuid.New()

	state := domain.NewState(userID, cardID)

	require.Equal(t, domain.State{UserID: userID, CardID: cardID, Ease: domain.InitialEase}, state)
	require.True(t, state.IsNew())
	require.True(t, state.IsDue(now))
}

func TestIsDue(t *testing.T) {
	state := reviewed(1, 1, domain.InitialEase)
	state.DueAt = now

	require.True(t, state.IsDue(now))
	require.True(t, state.IsDue(now.Add(time.Second)))
	require.False(t, state.IsDue(now.Add(-time.Second)))
}

func TestWasRecalledSince(t *testing.T) {
	day := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	s := domain.NewState(uuid.New(), uuid.New())
	require.False(t, s.WasRecalledSince(day))

	s.RetiredAt = day.AddDate(0, 0, -40)
	s.ReviewedAt = day.Add(2 * time.Hour)
	require.True(t, s.WasRecalledSince(day))
	require.False(t, s.WasRecalledSince(day.Add(3*time.Hour)))

	s.RetiredAt = s.ReviewedAt
	require.False(t, s.WasRecalledSince(day))
}

func TestAnswer(t *testing.T) {
	tests := []struct {
		name         string
		state        domain.State
		grade        domain.Grade
		wantInterval int
		wantReps     int
		wantLapses   int
		wantEase     float64
		wantDue      time.Time
	}{
		{name: "new good", state: domain.NewState(uuid.New(), uuid.New()), grade: domain.GradeGood, wantInterval: 1, wantReps: 1, wantEase: 2.5, wantDue: days(1)},
		{name: "new hard", state: domain.NewState(uuid.New(), uuid.New()), grade: domain.GradeHard, wantInterval: 1, wantReps: 1, wantEase: 2.35, wantDue: days(1)},
		{name: "new easy", state: domain.NewState(uuid.New(), uuid.New()), grade: domain.GradeEasy, wantInterval: 4, wantReps: 1, wantEase: 2.65, wantDue: days(4)},
		{name: "new again is not a lapse", state: domain.NewState(uuid.New(), uuid.New()), grade: domain.GradeAgain, wantInterval: 0, wantReps: 0, wantLapses: 0, wantEase: 2.3, wantDue: now.Add(domain.RelearnDelay)},
		{name: "second good", state: reviewed(1, 1, 2.5), grade: domain.GradeGood, wantInterval: 6, wantReps: 2, wantEase: 2.5, wantDue: days(6)},
		{name: "second easy", state: reviewed(1, 1, 2.5), grade: domain.GradeEasy, wantInterval: 8, wantReps: 2, wantEase: 2.65, wantDue: days(8)},
		{name: "mature good multiplies by ease", state: reviewed(2, 6, 2.5), grade: domain.GradeGood, wantInterval: 15, wantReps: 3, wantEase: 2.5, wantDue: days(15)},
		{name: "mature hard", state: reviewed(2, 6, 2.5), grade: domain.GradeHard, wantInterval: 7, wantReps: 3, wantEase: 2.35, wantDue: days(7)},
		{name: "mature easy", state: reviewed(2, 6, 2.5), grade: domain.GradeEasy, wantInterval: 21, wantReps: 3, wantEase: 2.65, wantDue: days(21)},
		{name: "good always grows", state: reviewed(3, 1, domain.MinEase), grade: domain.GradeGood, wantInterval: 2, wantReps: 4, wantEase: domain.MinEase, wantDue: days(2)},
		{name: "mature again is a lapse", state: reviewed(5, 30, 2.5), grade: domain.GradeAgain, wantInterval: 0, wantReps: 0, wantLapses: 1, wantEase: 2.3, wantDue: now.Add(domain.RelearnDelay)},
		{name: "ease never drops below minimum", state: reviewed(2, 6, 1.4), grade: domain.GradeAgain, wantInterval: 0, wantReps: 0, wantLapses: 1, wantEase: domain.MinEase, wantDue: now.Add(domain.RelearnDelay)},
		{name: "interval is capped", state: reviewed(9, domain.MaxIntervalDays, 2.5), grade: domain.GradeEasy, wantInterval: domain.MaxIntervalDays, wantReps: 10, wantEase: 2.65, wantDue: days(domain.MaxIntervalDays)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := tt.state

			require.NoError(t, state.Answer(tt.grade, now))

			require.Equal(t, tt.wantInterval, state.IntervalDays)
			require.Equal(t, tt.wantReps, state.Repetitions)
			require.Equal(t, tt.wantLapses, state.Lapses)
			require.InDelta(t, tt.wantEase, state.Ease, 1e-9)
			require.Equal(t, tt.wantDue, state.DueAt)
			require.Equal(t, now, state.ReviewedAt)
			require.False(t, state.IsNew())
			require.Equal(t, tt.state.UserID, state.UserID)
			require.Equal(t, tt.state.CardID, state.CardID)
		})
	}
}

func TestAnswerRejectsInvalidGrade(t *testing.T) {
	state := reviewed(2, 6, 2.5)
	before := state

	err := state.Answer(domain.Grade(0), now)

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.Equal(t, before, state)
}
