package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-users/internal/identity/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-users/internal/identity/domain"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) SaveAttempt(ctx context.Context, a domain.LoginAttempt) error {
	err := r.queries.InsertLoginAttempt(ctx, dbgen.InsertLoginAttemptParams{
		State:     a.State,
		Nonce:     a.Nonce,
		Verifier:  a.Verifier,
		ReturnTo:  a.ReturnTo,
		ExpiresAt: a.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("insert login attempt: %w", err)
	}

	return nil
}

func (r *Repository) TakeAttempt(ctx context.Context, state string) (domain.LoginAttempt, error) {
	row, err := r.queries.TakeLoginAttempt(ctx, state)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.LoginAttempt{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.LoginAttempt{}, fmt.Errorf("take login attempt: %w", err)
	}

	return domain.LoginAttempt{
		State:     row.State,
		Nonce:     row.Nonce,
		Verifier:  row.Verifier,
		ReturnTo:  row.ReturnTo,
		ExpiresAt: row.ExpiresAt.UTC(),
	}, nil
}

func (r *Repository) DeleteExpired(ctx context.Context, now time.Time) error {
	if err := r.queries.DeleteExpiredLoginAttempts(ctx, now); err != nil {
		return fmt.Errorf("delete expired login attempts: %w", err)
	}

	if err := r.queries.DeleteExpiredSessions(ctx, now); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}

	return nil
}

func (r *Repository) CreateSession(ctx context.Context, s domain.Session) error {
	err := r.queries.InsertSession(ctx, dbgen.InsertSessionParams{
		TokenHash:  s.TokenHash,
		UserID:     s.UserID,
		CreatedAt:  s.CreatedAt,
		ExpiresAt:  s.ExpiresAt,
		LastSeenAt: s.LastSeenAt,
	})
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}

	return nil
}

func (r *Repository) FindSession(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	row, err := r.queries.GetSession(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Session{}, fmt.Errorf("select session: %w", err)
	}

	return domain.Session{
		TokenHash:  row.TokenHash,
		UserID:     row.UserID,
		CreatedAt:  row.CreatedAt.UTC(),
		ExpiresAt:  row.ExpiresAt.UTC(),
		LastSeenAt: row.LastSeenAt.UTC(),
	}, nil
}

func (r *Repository) TouchSession(ctx context.Context, tokenHash []byte, lastSeenAt, expiresAt time.Time) error {
	affected, err := r.queries.TouchSession(ctx, dbgen.TouchSessionParams{
		TokenHash: tokenHash, LastSeenAt: lastSeenAt, ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteSession(ctx context.Context, tokenHash []byte) error {
	affected, err := r.queries.DeleteSession(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteUserSessions(ctx context.Context, userID uuid.UUID) (int64, error) {
	n, err := r.queries.DeleteUserSessions(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete user sessions: %w", err)
	}

	return n, nil
}

func (r *Repository) ListUserSessions(ctx context.Context, userID uuid.UUID) ([]domain.Session, error) {
	rows, err := r.queries.ListUserSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select user sessions: %w", err)
	}

	sessions := make([]domain.Session, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, domain.Session{
			TokenHash:  row.TokenHash,
			UserID:     row.UserID,
			CreatedAt:  row.CreatedAt.UTC(),
			ExpiresAt:  row.ExpiresAt.UTC(),
			LastSeenAt: row.LastSeenAt.UTC(),
		})
	}

	return sessions, nil
}

func (r *Repository) DeleteUserSession(ctx context.Context, userID uuid.UUID, idPrefix []byte) error {
	affected, err := r.queries.DeleteUserSession(ctx, dbgen.DeleteUserSessionParams{UserID: userID, IDPrefix: idPrefix})
	if err != nil {
		return fmt.Errorf("delete user session: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}
