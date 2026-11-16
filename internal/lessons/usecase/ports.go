package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/lessons/domain"
)

const Rate = 22050

type Audio struct {
	Samples []float32
	Rate    int
}

type Side struct {
	Text     string
	Voice    string
	Language string
}

type Card struct {
	ID    uuid.UUID
	Front Side
	Back  Side
}

type Deck struct {
	Name      string
	Cards     []Card
	Truncated bool
}

type Decks interface {
	Cards(ctx context.Context, ownerID, deckID uuid.UUID, limit int) (Deck, error)
}

type Speech interface {
	Render(ctx context.Context, ownerID uuid.UUID, text, voice string) (Audio, error)
	Speak(ctx context.Context, ownerID uuid.UUID, text, voice, subject string) error
}

type Stream interface {
	Write(samples []float32) error
	Close() ([]byte, error)
	Abort()
}

type Encoder interface {
	Stream(ctx context.Context, rate int) (Stream, error)
}

type Files interface {
	Store(ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte) (uuid.UUID, error)
}

type Repository interface {
	Insert(ctx context.Context, job domain.Job) error
	CountActive(ctx context.Context, ownerID uuid.UUID) (int, error)
	Get(ctx context.Context, ownerID, id uuid.UUID) (domain.Job, error)
	List(ctx context.Context, ownerID uuid.UUID, limit int) ([]domain.Job, error)
	Claim(ctx context.Context, now time.Time) (domain.Job, bool, error)
	Requeue(ctx context.Context, now time.Time) (int, error)
	Progress(ctx context.Context, id uuid.UUID, progress, clips int, now time.Time) error
	Finish(ctx context.Context, job domain.Job, now time.Time) error
	Cancel(ctx context.Context, ownerID, id uuid.UUID, now time.Time) (bool, error)
	Delete(ctx context.Context, ownerID, id uuid.UUID) (bool, error)
	ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID, now time.Time) (int, error)
	DeleteOwner(ctx context.Context, ownerID uuid.UUID) (int, error)
}

type Jobs interface {
	CreateLesson(ctx context.Context, ownerID, deckID uuid.UUID, script domain.Script) (domain.Job, error)
	CreateBundle(ctx context.Context, ownerID, deckID uuid.UUID, bundle domain.Bundle) (domain.Job, error)
	Get(ctx context.Context, ownerID, id uuid.UUID) (domain.Job, error)
	List(ctx context.Context, ownerID uuid.UUID) ([]domain.Job, error)
	Remove(ctx context.Context, ownerID, id uuid.UUID) error
}

type Clock func() time.Time
