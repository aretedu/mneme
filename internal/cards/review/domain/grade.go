package domain

type Grade int

const (
	GradeAgain Grade = iota + 1
	GradeHard
	GradeGood
	GradeEasy
)

const invalidGradeMessage = "grade must be one of again, hard, good, easy"

var gradeNames = map[Grade]string{
	GradeAgain: "again",
	GradeHard:  "hard",
	GradeGood:  "good",
	GradeEasy:  "easy",
}

func ParseGrade(raw string) (Grade, error) {
	for grade, name := range gradeNames {
		if name == raw {
			return grade, nil
		}
	}

	return 0, &ValidationError{Message: invalidGradeMessage}
}

func (g Grade) Valid() bool {
	_, ok := gradeNames[g]
	return ok
}

func (g Grade) String() string {
	if name, ok := gradeNames[g]; ok {
		return name
	}

	return "unknown"
}
