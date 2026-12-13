package domain

import (
	"errors"
	"math"
	"time"
	"uuid"
)

var (
	ErrNotFound = errors.New("poem not found")
	ErrInvalid  = errors.New("invalid answer")
	ErrStale    = errors.New("this step is no longer current: reload the lesson")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

type Stage string

const (
	StageRead    Stage = "read"
	StageFade1   Stage = "fade1"
	StageFade2   Stage = "fade2"
	StageLetters Stage = "letters"
	StageImages  Stage = "images"
	StageRecall  Stage = "recall"
	StageChain   Stage = "chain"
	StageLearned Stage = "learned"
)

const ModeReview = "review"

var pipeline = []Stage{
	StageRead, StageFade1, StageFade2, StageLetters, StageImages, StageRecall, StageChain, StageLearned,
}

func ParseStage(raw string) (Stage, bool) {
	for _, s := range pipeline {
		if string(s) == raw {
			return s, true
		}
	}

	return "", false
}

type Grade int

const (
	GradeAgain Grade = iota + 1
	GradeHard
	GradeGood
	GradeEasy
)

func ParseGrade(raw string) (Grade, error) {
	switch raw {
	case "again":
		return GradeAgain, nil
	case "hard":
		return GradeHard, nil
	case "good":
		return GradeGood, nil
	case "easy":
		return GradeEasy, nil
	}

	return 0, &ValidationError{Message: "grade must be one of again, hard, good, easy"}
}

type Stanza struct {
	Index     int
	Key       string
	Lines     int
	HasImages bool
}

const (
	InitialEase      = 2.5
	MinEase          = 1.3
	MaxIntervalDays  = 36500
	againEasePenalty = 0.2
	hardEasePenalty  = 0.15
	easyEaseBonus    = 0.15
	hardMultiplier   = 1.2
	easyMultiplier   = 1.3
)

type Progress struct {
	UserID       uuid.UUID
	PoemID       uuid.UUID
	StanzaKey    string
	Stage        Stage
	Ease         float64
	IntervalDays int
	Repetitions  int
	Lapses       int
	DueAt        *time.Time
	ReviewedAt   *time.Time
	UpdatedAt    time.Time
}

func NewProgress(userID, poemID uuid.UUID, key string) Progress {
	return Progress{UserID: userID, PoemID: poemID, StanzaKey: key, Stage: StageRead, Ease: InitialEase}
}

func (p Progress) Learned() bool {
	return p.Stage == StageLearned
}

func (p Progress) Due(now time.Time) bool {
	return p.Learned() && (p.DueAt == nil || !p.DueAt.After(now))
}

func (p Progress) Mode() string {
	if p.Learned() {
		return ModeReview
	}

	return string(p.Stage)
}

func applies(stage Stage, s Stanza) bool {
	switch stage {
	case StageImages:
		return s.HasImages
	case StageChain:
		return s.Index > 0
	case StageRead, StageFade1, StageFade2, StageLetters, StageRecall, StageLearned:
		return true
	}

	return true
}

func move(from Stage, steps int, s Stanza) Stage {
	at := 0

	for i, st := range pipeline {
		if st == from {
			at = i
		}
	}

	dir := 1
	if steps < 0 {
		dir, steps = -1, -steps
	}

	for steps > 0 {
		next := at + dir
		if next < 0 || next >= len(pipeline) {
			break
		}

		at = next
		if applies(pipeline[at], s) {
			steps--
		}
	}

	for !applies(pipeline[at], s) && at+1 < len(pipeline) {
		at++
	}

	return pipeline[at]
}

func (p *Progress) Normalize(s Stanza) {
	if !applies(p.Stage, s) {
		p.Stage = move(p.Stage, 0, s)
	}
}

func (p *Progress) Answer(grade Grade, s Stanza, now time.Time) error {
	if grade < GradeAgain || grade > GradeEasy {
		return &ValidationError{Message: "grade must be one of again, hard, good, easy"}
	}

	p.UpdatedAt = now
	if p.Learned() {
		p.review(grade, now)
		return nil
	}

	switch grade {
	case GradeAgain:
		p.Stage = move(p.Stage, -1, s)
	case GradeHard:
	case GradeGood:
		p.Stage = move(p.Stage, 1, s)
	case GradeEasy:
		p.Stage = move(p.Stage, 2, s)
	}

	if p.Learned() {
		p.Repetitions = 1
		p.IntervalDays = 1
		due := now.AddDate(0, 0, 1)
		p.DueAt = &due
		p.ReviewedAt = &now
	}

	return nil
}

func (p *Progress) review(grade Grade, now time.Time) {
	p.ReviewedAt = &now
	if grade == GradeAgain {
		p.Lapses++
		p.Repetitions = 0
		p.Ease = math.Max(MinEase, p.Ease-againEasePenalty)
		p.IntervalDays = 0
		p.DueAt = nil
		p.Stage = StageLetters

		return
	}

	var interval int

	switch grade {
	case GradeHard:
		p.Ease = math.Max(MinEase, p.Ease-hardEasePenalty)
		interval = max(1, scale(p.IntervalDays, hardMultiplier))
	case GradeAgain, GradeGood:
		interval = p.goodInterval()
	case GradeEasy:
		p.Ease += easyEaseBonus
		interval = max(p.goodInterval()+1, scale(p.goodInterval(), easyMultiplier))
	}

	p.Repetitions++
	p.IntervalDays = min(interval, MaxIntervalDays)
	due := now.AddDate(0, 0, p.IntervalDays)
	p.DueAt = &due
}

func (p Progress) goodInterval() int {
	if p.Repetitions <= 1 {
		return 6
	}

	return max(p.IntervalDays+1, scale(p.IntervalDays, p.Ease))
}

func scale(days int, factor float64) int {
	return int(math.Round(float64(days) * factor))
}

type Step struct {
	Stanza  Stanza
	Mode    string
	Stanzas []int
}

func Next(stanzas []Stanza, progress map[string]Progress, now time.Time) (*Step, *time.Time) {
	seen := map[string]bool{}
	for _, s := range stanzas {
		if seen[s.Key] {
			continue
		}

		seen[s.Key] = true
		if p, ok := progress[s.Key]; ok && p.Due(now) {
			return &Step{Stanza: s, Mode: ModeReview, Stanzas: []int{s.Index}}, nil
		}
	}

	for _, s := range stanzas {
		p, ok := progress[s.Key]
		if !ok {
			p = NewProgress(uuid.UUID{}, uuid.UUID{}, s.Key)
		}

		if p.Learned() {
			continue
		}

		p.Normalize(s)

		shown := []int{s.Index}
		if p.Stage == StageChain {
			shown = []int{s.Index - 1, s.Index}
		}

		return &Step{Stanza: s, Mode: string(p.Stage), Stanzas: shown}, nil
	}

	var next *time.Time
	for _, p := range progress {
		if p.DueAt != nil && (next == nil || p.DueAt.Before(*next)) {
			due := *p.DueAt
			next = &due
		}
	}

	return nil, next
}
