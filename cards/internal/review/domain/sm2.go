package domain

import (
	"math"
	"time"
)

type Scheduler interface {
	Next(s State, grade Grade, now time.Time) State
}

const (
	againEasePenalty  = 0.2
	hardEasePenalty   = 0.15
	easyEaseBonus     = 0.15
	hardMultiplier    = 1.2
	easyMultiplier    = 1.3
	firstInterval     = 1
	secondInterval    = 6
	firstEasyInterval = 4
)

type SM2 struct{}

func (SM2) Next(s State, grade Grade, now time.Time) State {
	if grade == GradeAgain {
		s.Ease = math.Max(MinEase, s.Ease-againEasePenalty)
		return relearn(s, now)
	}

	var interval int

	switch grade {
	case GradeAgain:
	case GradeHard:
		s.Ease = math.Max(MinEase, s.Ease-hardEasePenalty)

		interval = firstInterval
		if s.Repetitions > 0 {
			interval = max(firstInterval, scale(s.IntervalDays, hardMultiplier))
		}
	case GradeGood:
		interval = sm2Good(s)
	case GradeEasy:
		s.Ease += easyEaseBonus

		interval = firstEasyInterval
		if s.Repetitions > 0 {
			interval = max(sm2Good(s)+1, scale(sm2Good(s), easyMultiplier))
		}
	}

	s.Repetitions++

	return schedule(s, now, interval)
}

func sm2Good(s State) int {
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
