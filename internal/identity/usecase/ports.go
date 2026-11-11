package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-users/internal/identity/domain"
)

type Profile struct {
	Subject string
	Email   string
	Name    string
	Picture string
}

type Provider interface {
	Name() string
	AuthCodeURL(ctx context.Context, state, nonce, verifier string) (string, error)
	Exchange(ctx context.Context, code, verifier, nonce string) (Profile, error)
}

type Accounts interface {
	SignIn(ctx context.Context, provider string, profile Profile) (uuid.UUID, error)
}

type Repository interface {
	SaveAttempt(ctx context.Context, attempt domain.LoginAttempt) error
	TakeAttempt(ctx context.Context, state string) (domain.LoginAttempt, error)
	DeleteExpired(ctx context.Context, now time.Time) error
	CreateSession(ctx context.Context, session domain.Session) error
	FindSession(ctx context.Context, tokenHash []byte) (domain.Session, error)
	TouchSession(ctx context.Context, tokenHash []byte, lastSeenAt, expiresAt time.Time) error
	DeleteSession(ctx context.Context, tokenHash []byte) error
	DeleteUserSessions(ctx context.Context, userID uuid.UUID) error
}

type Settings struct {
	SessionTTL time.Duration
	RenewAfter time.Duration
	LoginTTL   time.Duration
}

type Completed struct {
	Token     string
	UserID    uuid.UUID
	ExpiresAt time.Time
	ReturnTo  string
}

type Clock func() time.Time

type Secrets func() string
