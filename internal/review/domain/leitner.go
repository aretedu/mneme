package domain

import "time"

var LeitnerBoxes = []int{1, 3, 7, 14, 30, 60, 120, 240}

type Leitner struct{}

func (Leitner) Next(s State, grade Grade, now time.Time) State {
	box := min(s.Repetitions, len(LeitnerBoxes))

	switch grade {
	case GradeAgain:
		return relearn(s, now)
	case GradeHard:
		box = max(box, 1)
	case GradeGood:
		box++
	case GradeEasy:
		box += 2
	}

	box = min(box, len(LeitnerBoxes))
	s.Repetitions = box

	return schedule(s, now, LeitnerBoxes[box-1])
}
