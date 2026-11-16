package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

var (
	ErrNotFound     = errors.New("job not found")
	ErrInvalid      = errors.New("invalid job")
	ErrTooManyJobs  = errors.New("too many audio jobs are running, wait for one to finish")
	ErrDeckNotFound = errors.New("deck not found")
	ErrEmptyDeck    = errors.New("the deck has no cards to say")
	ErrTooLong      = errors.New("the lesson is too long")
	ErrBusy         = errors.New("speech is busy")
	ErrNothingToSay = errors.New("nothing to say")
	ErrStorageFull  = errors.New("your library is full: delete files you no longer need to free up space")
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

type Kind string

const (
	KindLesson Kind = "lesson"
	KindBundle Kind = "bundle"
)

type Status string

const (
	StatusQueued   Status = "queued"
	StatusRunning  Status = "running"
	StatusDone     Status = "done"
	StatusFailed   Status = "failed"
	StatusCanceled Status = "canceled"
)

func (s Status) Active() bool {
	return s == StatusQueued || s == StatusRunning
}

type Side string

const (
	Front Side = "front"
	Back  Side = "back"
)

type Order string

const (
	OrderDeck    Order = "deck"
	OrderShuffle Order = "shuffle"
	OrderReverse Order = "reverse"
)

const (
	MaxTitleRunes = 120
	MaxSteps      = 12
	MaxRepeat     = 5
	MaxStepRepeat = 3
	MaxPause      = 10.0
	MaxGap        = 10.0
	MaxVoiceRef   = 80
)

type Step struct {
	Say    Side    `json:"say,omitempty"`
	Pause  float64 `json:"pause,omitempty"`
	Voice  string  `json:"voice,omitempty"`
	Repeat int     `json:"repeat,omitempty"`
}

type Script struct {
	Title  string  `json:"title"`
	Order  Order   `json:"order"`
	Limit  int     `json:"limit"`
	Repeat int     `json:"repeat"`
	Gap    float64 `json:"gap"`
	Front  string  `json:"front,omitempty"`
	Back   string  `json:"back,omitempty"`
	Steps  []Step  `json:"steps"`
	Seed   int64   `json:"seed,omitempty"`
}

func DefaultSteps() []Step {
	return []Step{{Say: Front}, {Pause: 2}, {Say: Back}, {Pause: 1}}
}

func (s Script) Normalize(maxCards int) (Script, error) {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	s.Title = strings.Join(strings.Fields(s.Title), " ")
	if !utf8.ValidString(s.Title) || utf8.RuneCountInString(s.Title) > MaxTitleRunes {
		add("title must be valid text up to %d characters", MaxTitleRunes)
	}
	switch s.Order {
	case "":
		s.Order = OrderDeck
	case OrderDeck, OrderShuffle, OrderReverse:
	default:
		add("order must be deck, shuffle or reverse")
	}
	switch {
	case s.Limit == 0 || s.Limit > maxCards:
		s.Limit = maxCards
	case s.Limit < 0:
		add("limit must not be negative")
	}
	switch {
	case s.Repeat == 0:
		s.Repeat = 1
	case s.Repeat < 0 || s.Repeat > MaxRepeat:
		add("repeat must be between 1 and %d", MaxRepeat)
	}
	if bad(s.Gap, MaxGap) {
		add("gap must be between 0 and %.0f seconds", MaxGap)
	}
	if err := voiceRef(s.Front); err != "" {
		add("front voice %s", err)
	}
	if err := voiceRef(s.Back); err != "" {
		add("back voice %s", err)
	}
	if len(s.Steps) == 0 {
		s.Steps = DefaultSteps()
	}
	if len(s.Steps) > MaxSteps {
		add("at most %d steps", MaxSteps)
	}
	says := 0
	for i := range s.Steps {
		step := &s.Steps[i]
		n := i + 1
		switch {
		case step.Say != "" && step.Pause != 0:
			add("step %d: either say or pause", n)
		case step.Say == Front || step.Say == Back:
			says++
		case step.Say != "":
			add("step %d: say must be front or back", n)
		case bad(step.Pause, MaxPause) || step.Pause == 0:
			add("step %d: pause must be between 0 and %.0f seconds", n, MaxPause)
		}
		switch {
		case step.Repeat == 0:
			step.Repeat = 1
		case step.Repeat < 0 || step.Repeat > MaxStepRepeat:
			add("step %d: repeat must be between 1 and %d", n, MaxStepRepeat)
		}
		if err := voiceRef(step.Voice); err != "" {
			add("step %d: voice %s", n, err)
		}
	}
	if says == 0 && len(s.Steps) <= MaxSteps {
		add("the steps must say at least one side")
	}
	if len(problems) > 0 {
		return Script{}, &ValidationError{Message: strings.Join(problems, "; ")}
	}
	return s, nil
}

type Bundle struct {
	Front string `json:"front,omitempty"`
	Back  string `json:"back,omitempty"`
	Sides []Side `json:"sides"`
}

func (b Bundle) Normalize() (Bundle, error) {
	var problems []string
	if err := voiceRef(b.Front); err != "" {
		problems = append(problems, "front voice "+err)
	}
	if err := voiceRef(b.Back); err != "" {
		problems = append(problems, "back voice "+err)
	}
	if len(b.Sides) == 0 {
		b.Sides = []Side{Front, Back}
	}
	seen := map[Side]bool{}
	for _, side := range b.Sides {
		if side != Front && side != Back {
			problems = append(problems, "sides must be front or back")
			continue
		}
		if seen[side] {
			problems = append(problems, "sides must not repeat")
		}
		seen[side] = true
	}
	if len(problems) > 0 {
		return Bundle{}, &ValidationError{Message: strings.Join(problems, "; ")}
	}
	return b, nil
}

type Job struct {
	ID         uuid.UUID
	OwnerID    uuid.UUID
	Kind       Kind
	DeckID     uuid.UUID
	Title      string
	Script     *Script
	Bundle     *Bundle
	Status     Status
	Progress   int
	FileID     *uuid.UUID
	Clips      int
	DurationMs int64
	Error      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	StartedAt  *time.Time
	FinishedAt *time.Time
}

func NewLesson(id, owner, deck uuid.UUID, script Script, now time.Time) Job {
	return Job{ID: id, OwnerID: owner, Kind: KindLesson, DeckID: deck, Title: script.Title, Script: &script, Status: StatusQueued, CreatedAt: now, UpdatedAt: now}
}

func NewBundle(id, owner, deck uuid.UUID, bundle Bundle, now time.Time) Job {
	return Job{ID: id, OwnerID: owner, Kind: KindBundle, DeckID: deck, Bundle: &bundle, Status: StatusQueued, CreatedAt: now, UpdatedAt: now}
}

func SubjectOf(cardID uuid.UUID, side Side) string {
	return "cards/" + cardID.String() + "/" + string(side)
}

func bad(v, limit float64) bool {
	return math.IsNaN(v) || v < 0 || v > limit
}

func voiceRef(ref string) string {
	if len(ref) > MaxVoiceRef {
		return "is too long"
	}
	return ""
}
