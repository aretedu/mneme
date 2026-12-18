package domain

import (
	"errors"
	"slices"
	"time"
	"uuid"
)

type SessionKind string

const (
	SessionDue   SessionKind = "due"
	SessionRound SessionKind = "round"
)

const RepeatGap = 3

var (
	ErrNoSession     = errors.New("no review session")
	ErrNotCurrent    = errors.New("this card is not the current one; reload the review")
	ErrNothingToUndo = errors.New("nothing to undo")
	ErrSessionStale  = errors.New("the review session changed meanwhile; reload the review")
)

type Session struct {
	UserID    uuid.UUID
	DeckID    uuid.UUID
	Kind      SessionKind
	Cards     []uuid.UUID
	Repeats   []uuid.UUID
	Reviewed  int
	Steps     int
	Version   int
	StartedAt time.Time
	UpdatedAt time.Time
}

type Step struct {
	Seq             int
	CardID          uuid.UUID
	LogID           uuid.UUID
	Before          State
	HadState        bool
	AfterReviewedAt time.Time
	Requeued        bool
	Repeats         []uuid.UUID
	Reviewed        int
}

func NewSession(userID, deckID uuid.UUID, kind SessionKind, cards []uuid.UUID, now time.Time) Session {
	return Session{
		UserID: userID, DeckID: deckID, Kind: kind, Cards: slices.Clone(cards), Repeats: []uuid.UUID{},
		StartedAt: now, UpdatedAt: now,
	}
}

func (s Session) Current() (uuid.UUID, bool) {
	if len(s.Cards) == 0 {
		return uuid.UUID{}, false
	}

	return s.Cards[0], true
}

func (s Session) Finished() bool {
	return len(s.Cards) == 0
}

func (s Session) IsRepeat(cardID uuid.UUID) bool {
	return slices.Contains(s.Repeats, cardID)
}

func (s Session) Advance(grade Grade, now time.Time) (Session, Step, error) {
	current, ok := s.Current()
	if !ok {
		return s, Step{}, ErrNoSession
	}

	step := Step{
		Seq: s.Steps + 1, CardID: current, Repeats: slices.Clone(s.Repeats), Reviewed: s.Reviewed,
	}
	next := s
	next.Cards = slices.Clone(s.Cards[1:])

	if i := slices.Index(s.Repeats, current); i >= 0 {
		next.Repeats = slices.Delete(slices.Clone(s.Repeats), i, i+1)
	} else {
		next.Repeats = slices.Clone(s.Repeats)
		next.Reviewed++
	}

	if grade == GradeAgain || grade == GradeHard {
		at := min(len(next.Cards), RepeatGap)
		next.Cards = slices.Insert(next.Cards, at, current)
		next.Repeats = append(next.Repeats, current)
		step.Requeued = true
	}

	next.Steps = step.Seq
	next.UpdatedAt = now

	return next, step, nil
}

func (s Session) Undo(step Step, now time.Time) Session {
	next := s
	next.Cards = slices.Clone(s.Cards)

	if step.Requeued {
		if i := slices.Index(next.Cards, step.CardID); i >= 0 {
			next.Cards = slices.Delete(next.Cards, i, i+1)
		}
	}

	next.Cards = slices.Insert(next.Cards, 0, step.CardID)
	next.Repeats = slices.Clone(step.Repeats)
	next.Reviewed = step.Reviewed
	next.Steps = max(0, step.Seq-1)
	next.UpdatedAt = now

	return next
}

func (s Session) Keep(exists func(uuid.UUID) bool) (Session, bool) {
	keep := func(ids []uuid.UUID) []uuid.UUID {
		return slices.DeleteFunc(slices.Clone(ids), func(id uuid.UUID) bool { return !exists(id) })
	}

	next := s
	next.Cards = keep(s.Cards)
	next.Repeats = keep(s.Repeats)

	return next, len(next.Cards) != len(s.Cards) || len(next.Repeats) != len(s.Repeats)
}

func (s Session) Shuffle(swap func(n int, swap func(i, j int)), now time.Time) Session {
	next := s
	next.Cards = slices.Clone(s.Cards)
	swap(len(next.Cards), func(i, j int) { next.Cards[i], next.Cards[j] = next.Cards[j], next.Cards[i] })
	next.UpdatedAt = now

	return next
}

func (st Step) Revertible(current State, ok bool) bool {
	return ok && current.ReviewedAt.Equal(st.AfterReviewedAt)
}
