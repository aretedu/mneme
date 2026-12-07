package domain

import (
	"math"
	"time"
)

const (
	fsrsDecay         = -0.5
	fsrsMinStability  = 0.01
	fsrsMinDifficulty = 1
	fsrsMaxDifficulty = 10
)

var fsrsFactor = math.Pow(0.9, 1/fsrsDecay) - 1

var FSRSDefaultWeights = [19]float64{
	0.40255, 1.18385, 3.173, 15.69105, 7.1949, 0.5345, 1.4604, 0.0046, 1.54575, 0.1192,
	1.01925, 1.9395, 0.11, 0.29605, 2.2698, 0.2315, 2.9898, 0.51655, 0.6621,
}

type FSRS struct {
	W         [19]float64
	Retention float64
}

func NewFSRS(retention float64) FSRS {
	if retention < MinRetention || retention > MaxRetention {
		retention = DefaultRetention
	}

	return FSRS{W: FSRSDefaultWeights, Retention: retention}
}

func (f FSRS) Next(s State, grade Grade, now time.Time) State {
	g := float64(grade)
	if s.IsNew() {
		s.Stability = f.initialStability(grade)
		s.Difficulty = f.initialDifficulty(g)
	} else {
		s = f.prime(s)

		elapsed := now.Sub(s.ReviewedAt).Hours() / 24
		switch {
		case elapsed < 1:
			s.Stability = s.Stability * math.Exp(f.W[17]*(g-3+f.W[18]))
		case grade == GradeAgain:
			s.Stability = f.forgetStability(s.Difficulty, s.Stability, f.Retrievability(elapsed, s.Stability))
		default:
			s.Stability = f.recallStability(s.Difficulty, s.Stability, f.Retrievability(elapsed, s.Stability), grade)
		}

		s.Difficulty = f.nextDifficulty(s.Difficulty, g)
	}

	s.Stability = math.Max(fsrsMinStability, s.Stability)

	if grade == GradeAgain {
		return relearn(s, now)
	}

	s.Repetitions++

	return schedule(s, now, f.Interval(s.Stability))
}

func (f FSRS) Retrievability(elapsedDays, stability float64) float64 {
	return math.Pow(1+fsrsFactor*elapsedDays/stability, fsrsDecay)
}

func (f FSRS) Interval(stability float64) int {
	days := stability / fsrsFactor * (math.Pow(f.Retention, 1/fsrsDecay) - 1)
	return int(math.Round(math.Min(days, MaxIntervalDays)))
}

func (f FSRS) prime(s State) State {
	if s.Stability > 0 && s.Difficulty > 0 {
		return s
	}

	s.Stability = math.Max(float64(s.IntervalDays), 1)
	s.Difficulty = clampDifficulty(5 + (InitialEase-s.Ease)*5/(InitialEase-MinEase))

	return s
}

func (f FSRS) initialStability(grade Grade) float64 {
	return f.W[grade-1]
}

func (f FSRS) initialDifficulty(g float64) float64 {
	return clampDifficulty(f.W[4] - math.Exp(f.W[5]*(g-1)) + 1)
}

func (f FSRS) nextDifficulty(d, g float64) float64 {
	damped := d - f.W[6]*(g-3)*(10-d)/9
	reverted := f.W[7]*f.initialDifficulty(4) + (1-f.W[7])*damped

	return clampDifficulty(reverted)
}

func (f FSRS) recallStability(d, s, r float64, grade Grade) float64 {
	bonus := 1.0

	switch grade {
	case GradeHard:
		bonus = f.W[15]
	case GradeEasy:
		bonus = f.W[16]
	case GradeAgain, GradeGood:
	}

	return s * (1 + math.Exp(f.W[8])*(11-d)*math.Pow(s, -f.W[9])*(math.Exp(f.W[10]*(1-r))-1)*bonus)
}

func (f FSRS) forgetStability(d, s, r float64) float64 {
	forgotten := f.W[11] * math.Pow(d, -f.W[12]) * (math.Pow(s+1, f.W[13]) - 1) * math.Exp(f.W[14]*(1-r))
	return math.Min(forgotten, s/math.Exp(f.W[17]*f.W[18]))
}

func clampDifficulty(d float64) float64 {
	return math.Min(fsrsMaxDifficulty, math.Max(fsrsMinDifficulty, d))
}
