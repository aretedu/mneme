package domain

import (
	"time"
	"uuid"
)

const (
	InitialEase     = 2.5
	MinEase         = 1.3
	MaxIntervalDays = 36500
	RelearnDelay    = 10 * time.Minute
)

type State struct {
	UserID       uuid.UUID
	CardID       uuid.UUID
	Ease         float64
	IntervalDays int
	Repetitions  int
	Lapses       int
	Stability    float64
	Difficulty   float64
	Streak       int
	Reviews      int
	DueAt        time.Time
	ReviewedAt   time.Time
	RetiredAt    time.Time
}

func NewState(userID, cardID uuid.UUID) State {
	return State{UserID: userID, CardID: cardID, Ease: InitialEase}
}

func (s State) IsNew() bool {
	return s.ReviewedAt.IsZero()
}

func (s State) IsRetired() bool {
	return !s.RetiredAt.IsZero()
}

func (s State) WasRecalledSince(t time.Time) bool {
	return s.IsRetired() && !s.ReviewedAt.Before(t) && s.RetiredAt.Before(s.ReviewedAt)
}

func (s State) IsDue(now time.Time) bool {
	if s.IsRetired() {
		return false
	}

	return s.IsNew() || !s.DueAt.After(now)
}

func Review(s State, grade Grade, now time.Time, settings Settings) (State, error) {
	if !grade.Valid() {
		return State{}, &ValidationError{Message: invalidGradeMessage}
	}

	if err := settings.Validate(); err != nil {
		return State{}, err
	}

	next := settings.Scheduler().Next(s, grade, now)
	next.ReviewedAt = now
	next.Reviews = s.Reviews + 1

	switch {
	case grade == GradeAgain:
		next.Streak = 0
		next.RetiredAt = time.Time{}
	case grade >= GradeGood:
		next.Streak = s.Streak + 1
	}

	if !next.IsRetired() && settings.RetireAfter > 0 && next.Streak >= settings.RetireAfter {
		next.RetiredAt = now
	}

	return next, nil
}

func (s *State) Answer(grade Grade, now time.Time) error {
	next, err := Review(*s, grade, now, Settings{Algorithm: AlgorithmSM2, Retention: DefaultRetention})
	if err != nil {
		return err
	}

	*s = next

	return nil
}

func (s State) Restored() State {
	s.RetiredAt = time.Time{}
	s.Streak = 0

	return s
}

func schedule(s State, now time.Time, days int) State {
	s.IntervalDays = min(max(days, 1), MaxIntervalDays)
	s.DueAt = now.AddDate(0, 0, s.IntervalDays)

	return s
}

func relearn(s State, now time.Time) State {
	if s.Repetitions > 0 {
		s.Lapses++
	}

	s.Repetitions = 0
	s.IntervalDays = 0
	s.DueAt = now.Add(RelearnDelay)

	return s
}
