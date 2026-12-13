package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/verse"
)

var (
	ErrNotFound     = errors.New("association not found")
	ErrPoemNotFound = errors.New("poem not found")
	ErrInvalid      = errors.New("invalid association")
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

const (
	MinSide           = 64
	MaxSide           = 1024
	MaxStrokes        = 400
	MaxPoints         = 40000
	MaxStrokeWidth    = 64
	MaxRangeLines     = 8
	MaxPerPoem        = 300
	DefaultBackground = "#ffffff"
)

var colorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

type Stroke struct {
	Color  string `json:"color"`
	Width  int    `json:"width"`
	Erase  bool   `json:"erase,omitempty"`
	Points []int  `json:"points"`
}

type Drawing struct {
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	Background string   `json:"background"`
	Strokes    []Stroke `json:"strokes"`
}

func (d *Drawing) Validate() error {
	d.Background = strings.ToLower(strings.TrimSpace(d.Background))
	if d.Background == "" {
		d.Background = DefaultBackground
	}

	switch {
	case d.Width < MinSide || d.Width > MaxSide || d.Height < MinSide || d.Height > MaxSide:
		return &ValidationError{
			Message: fmt.Sprintf("the canvas must be between %d and %d pixels on each side", MinSide, MaxSide),
		}
	case !colorPattern.MatchString(d.Background):
		return &ValidationError{Message: "background must be a #rrggbb color"}
	case len(d.Strokes) > MaxStrokes:
		return &ValidationError{Message: fmt.Sprintf("the drawing has too many strokes: at most %d", MaxStrokes)}
	}

	if d.Strokes == nil {
		d.Strokes = []Stroke{}
	}

	total := 0

	for i := range d.Strokes {
		s := &d.Strokes[i]

		s.Color = strings.ToLower(strings.TrimSpace(s.Color))
		switch {
		case !colorPattern.MatchString(s.Color):
			return &ValidationError{Message: "stroke color must be a #rrggbb color"}
		case s.Width < 1 || s.Width > MaxStrokeWidth:
			return &ValidationError{Message: fmt.Sprintf("stroke width must be between 1 and %d", MaxStrokeWidth)}
		case len(s.Points) < 2 || len(s.Points)%2 != 0:
			return &ValidationError{Message: "a stroke needs x,y point pairs"}
		}

		for j := 0; j < len(s.Points); j += 2 {
			x, y := s.Points[j], s.Points[j+1]
			if x < 0 || y < 0 || x > d.Width || y > d.Height {
				return &ValidationError{Message: "a stroke point is outside the canvas"}
			}
		}

		total += len(s.Points) / 2
	}

	if total > MaxPoints {
		return &ValidationError{Message: fmt.Sprintf("the drawing is too detailed: at most %d points", MaxPoints)}
	}

	return nil
}

func (d Drawing) Empty() bool {
	return len(d.Strokes) == 0
}

type Association struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	PoemID    uuid.UUID
	LineStart int
	LineEnd   int
	Anchor    string
	Detached  bool
	Drawing   Drawing
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(
	id, userID, poemID uuid.UUID, lines []verse.Line, start, end int, drawing Drawing, now time.Time,
) (Association, error) {
	a := Association{ID: id, UserID: userID, PoemID: poemID, CreatedAt: now}
	if err := a.Place(lines, start, end, now); err != nil {
		return Association{}, err
	}

	if err := a.Draw(drawing, now); err != nil {
		return Association{}, err
	}

	return a, nil
}

func (a *Association) Place(lines []verse.Line, start, end int, now time.Time) error {
	switch {
	case start < 0 || end < start || end >= len(lines):
		return &ValidationError{Message: "the lines are outside the poem"}
	case end-start >= MaxRangeLines:
		return &ValidationError{Message: fmt.Sprintf("an association can cover at most %d lines", MaxRangeLines)}
	}

	a.LineStart, a.LineEnd = start, end
	a.Anchor = Anchor(lines, start, end)
	a.Detached = false
	a.UpdatedAt = now

	return nil
}

func (a *Association) Draw(d Drawing, now time.Time) error {
	if err := d.Validate(); err != nil {
		return err
	}

	if d.Empty() {
		return &ValidationError{Message: "draw something first"}
	}

	a.Drawing = d
	a.UpdatedAt = now

	return nil
}

func Anchor(lines []verse.Line, start, end int) string {
	keys := make([]string, 0, end-start+1)
	for i := start; i <= end; i++ {
		keys = append(keys, verse.Key(lines[i].Text))
	}

	return strings.Join(keys, "\n")
}

func (a *Association) Reanchor(lines []verse.Line, now time.Time) bool {
	size := a.LineEnd - a.LineStart + 1
	best := -1

	for i := 0; i+size <= len(lines); i++ {
		if Anchor(lines, i, i+size-1) != a.Anchor {
			continue
		}

		if best < 0 || abs(i-a.LineStart) < abs(best-a.LineStart) {
			best = i
		}
	}

	before := *a
	if best >= 0 {
		a.LineStart, a.LineEnd, a.Detached = best, best+size-1, false
	} else {
		a.Detached = true
		if len(lines) > 0 {
			a.LineStart = min(a.LineStart, len(lines)-1)
			a.LineEnd = min(max(a.LineEnd, a.LineStart), len(lines)-1)
		}
	}

	changed := before.LineStart != a.LineStart || before.LineEnd != a.LineEnd || before.Detached != a.Detached
	if changed {
		a.UpdatedAt = now
	}

	return changed
}

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
