package domain

import (
	"math"
	"time"
	"uuid"
)

const (
	InitialEase     = 2.5
	MinEase         = 1.3
	MaxIntervalDays = 36500
	RelearnDelay    = 10 * time.Minute

	againEasePenalty  = 0.2
	hardEasePenalty   = 0.15
	easyEaseBonus     = 0.15
	hardMultiplier    = 1.2
	easyMultiplier    = 1.3
	firstInterval     = 1
	secondInterval    = 6
	firstEasyInterval = 4
)

type State struct {
	UserID       uuid.UUID
	CardID       uuid.UUID
	Ease         float64
	IntervalDays int
	Repetitions  int
	Lapses       int
	DueAt        time.Time
	ReviewedAt   time.Time
}

func NewState(userID, cardID uuid.UUID) State {
	return State{UserID: userID, CardID: cardID, Ease: InitialEase}
}

func (s State) IsNew() bool {
	return s.ReviewedAt.IsZero()
}

func (s State) IsDue(now time.Time) bool {
	return s.IsNew() || !s.DueAt.After(now)
}

func (s *State) Answer(grade Grade, now time.Time) error {
	if !grade.Valid() {
		return &ValidationError{Message: invalidGradeMessage}
	}

	if grade == GradeAgain {
		if s.Repetitions > 0 {
			s.Lapses++
		}
		s.Repetitions = 0
		s.Ease = math.Max(MinEase, s.Ease-againEasePenalty)
		s.IntervalDays = 0
		s.DueAt = now.Add(RelearnDelay)
		s.ReviewedAt = now
		return nil
	}

	var interval int
	switch grade {
	case GradeHard:
		s.Ease = math.Max(MinEase, s.Ease-hardEasePenalty)
		interval = firstInterval
		if s.Repetitions > 0 {
			interval = max(firstInterval, scale(s.IntervalDays, hardMultiplier))
		}
	case GradeGood:
		interval = s.goodInterval()
	case GradeEasy:
		s.Ease += easyEaseBonus
		interval = firstEasyInterval
		if s.Repetitions > 0 {
			interval = max(s.goodInterval()+1, scale(s.goodInterval(), easyMultiplier))
		}
	}

	s.Repetitions++
	s.IntervalDays = min(interval, MaxIntervalDays)
	s.DueAt = now.AddDate(0, 0, s.IntervalDays)
	s.ReviewedAt = now
	return nil
}

func (s State) goodInterval() int {
	switch s.Repetitions {
	case 0:
		return firstInterval
	case 1:
		return secondInterval
	default:
		return max(s.IntervalDays+1, scale(s.IntervalDays, s.Ease))
	}
}

func scale(days int, factor float64) int {
	return int(math.Round(float64(days) * factor))
}
