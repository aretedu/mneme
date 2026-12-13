package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-users/internal/accounts/domain"
)

const (
	MaxBatch       = 100
	MaxSearchLimit = 100
)

type Accounts interface {
	SignIn(ctx context.Context, profile domain.ExternalProfile) (domain.User, error)
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	BatchGet(ctx context.Context, ids []uuid.UUID) ([]domain.User, error)
	Rename(ctx context.Context, id uuid.UUID, name string) (domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Page struct {
	Users      []domain.User
	Identities map[uuid.UUID][]domain.Identity
	Total      int64
}

type Repository interface {
	FindByIdentity(ctx context.Context, provider, subject string) (domain.User, bool, error)
	Create(ctx context.Context, user domain.User, identity domain.Identity) error
	TouchIdentity(ctx context.Context, provider, subject, email string, at time.Time) error
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	List(ctx context.Context, ids []uuid.UUID) ([]domain.User, error)
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	Search(ctx context.Context, query string, limit, offset int) ([]domain.User, int64, error)
	Identities(ctx context.Context, userIDs []uuid.UUID) ([]domain.Identity, error)
	FindIDsByEmail(ctx context.Context, email string) ([]uuid.UUID, error)
	SetRole(ctx context.Context, id uuid.UUID, role domain.Role, at time.Time) error
	SetBlocked(ctx context.Context, id uuid.UUID, blockedAt *time.Time, reason string, at time.Time) error
}

type DeleteHook func(ctx context.Context, userID uuid.UUID) error

type Clock func() time.Time
