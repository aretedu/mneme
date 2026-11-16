package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
)

type Audio struct {
	Samples []float32
	Rate    int
}

func (a Audio) Duration() time.Duration {
	if a.Rate == 0 {
		return 0
	}
	return time.Duration(float64(len(a.Samples)) / float64(a.Rate) * float64(time.Second))
}

type Engine interface {
	Tokens(voice domain.Voice) (func(rune) bool, error)
	Generate(ctx context.Context, voice domain.Voice, phonemes []rune, params domain.Params) (Audio, error)
}

type Phonemizer interface {
	Phonemize(ctx context.Context, espeakVoice, text string) (string, error)
}

type Encoder interface {
	Shift(ctx context.Context, audio Audio, semitones float64) (Audio, error)
	Encode(ctx context.Context, audio Audio) ([]byte, error)
	Stream(ctx context.Context, rate int) (Stream, error)
}

type Stream interface {
	Write(samples []float32) error
	Close() ([]byte, error)
	Abort()
}

type Files interface {
	Store(ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte) (uuid.UUID, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error
}

type Repository interface {
	ListCharacters(ctx context.Context, ownerID uuid.UUID) ([]domain.Character, error)
	GetCharacter(ctx context.Context, ownerID, id uuid.UUID) (domain.Character, error)
	InsertCharacter(ctx context.Context, c domain.Character) error
	UpdateCharacter(ctx context.Context, c domain.Character) error
	DeleteCharacter(ctx context.Context, ownerID, id uuid.UUID) error
	CountCharacters(ctx context.Context, ownerID uuid.UUID) (int, error)
	SetPublic(ctx context.Context, ownerID, id uuid.UUID, publishedAt *time.Time, at time.Time) error
	GetPublic(ctx context.Context, id uuid.UUID) (domain.Character, error)
	ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Character, error)
	IncrementCopies(ctx context.Context, id uuid.UUID) error

	FindClip(ctx context.Context, ownerID uuid.UUID, hash string) (domain.Clip, error)
	InsertClip(ctx context.Context, clip domain.Clip) (replaced []domain.Clip, err error)
	ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (int, error)
	DeleteOwner(ctx context.Context, ownerID uuid.UUID) (characters, clips int, err error)
}

type SpeechRequest struct {
	Text    string
	Voice   domain.VoiceRef
	Params  domain.ParamsPatch
	Subject string
}

type Speech struct {
	Clip   domain.Clip
	Cached bool
}

type Speaker interface {
	Voices() []domain.Voice
	Speak(ctx context.Context, ownerID uuid.UUID, req SpeechRequest) (Speech, error)
	Preview(ctx context.Context, ownerID uuid.UUID, req SpeechRequest) ([]byte, error)
	Render(ctx context.Context, ownerID uuid.UUID, req SpeechRequest) (Audio, error)

	ListCharacters(ctx context.Context, ownerID uuid.UUID) ([]domain.Character, error)
	CreateCharacter(ctx context.Context, ownerID uuid.UUID, in CharacterInput) (domain.Character, error)
	UpdateCharacter(ctx context.Context, ownerID, id uuid.UUID, in CharacterInput) (domain.Character, error)
	DeleteCharacter(ctx context.Context, ownerID, id uuid.UUID) error
	PublishCharacter(ctx context.Context, ownerID, id uuid.UUID, public bool) (domain.Character, error)
	BrowseCharacters(ctx context.Context, query string, limit, offset int) ([]domain.Character, error)
	CopyCharacter(ctx context.Context, ownerID, id uuid.UUID) (domain.Character, error)
}

type CharacterInput struct {
	Name    string
	VoiceID string
	Params  domain.Params
}

type Clock func() time.Time
