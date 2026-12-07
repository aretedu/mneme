package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	dbgen "github.com/aretedu/mneme-users/internal/accounts/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
)

const uniqueViolation = "23505"

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      Querier
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) FindByIdentity(ctx context.Context, provider, subject string) (domain.User, bool, error) {
	row, err := r.queries.FindUserByIdentity(ctx, dbgen.FindUserByIdentityParams{Provider: provider, Subject: subject})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, false, nil
	}

	if err != nil {
		return domain.User{}, false, fmt.Errorf("select user by identity: %w", err)
	}

	return toDomain(row), true, nil
}

func (r *Repository) Create(ctx context.Context, user domain.User, identity domain.Identity) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()
	q := r.queries.WithTx(tx)

	if err := q.InsertUser(ctx, dbgen.InsertUserParams{
		ID:          user.ID,
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarURL,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}); err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	err = q.InsertIdentity(ctx, dbgen.InsertIdentityParams{
		Provider:     identity.Provider,
		Subject:      identity.Subject,
		UserID:       identity.UserID,
		Email:        identity.Email,
		CreatedAt:    identity.CreatedAt,
		LastSignInAt: identity.LastSignInAt,
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return domain.ErrConflict
	}

	if err != nil {
		return fmt.Errorf("insert identity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) TouchIdentity(ctx context.Context, provider, subject, email string, at time.Time) error {
	affected, err := r.queries.TouchIdentity(ctx, dbgen.TouchIdentityParams{
		Provider: provider, Subject: subject, Email: email, LastSignInAt: at,
	})
	if err != nil {
		return fmt.Errorf("update identity: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	row, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("select user: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, ids []uuid.UUID) ([]domain.User, error) {
	rows, err := r.queries.ListUsers(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}

	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toDomain(row))
	}

	return users, nil
}

func (r *Repository) Update(ctx context.Context, user domain.User) error {
	affected, err := r.queries.UpdateUser(ctx, dbgen.UpdateUserParams{
		ID:          user.ID,
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarURL,
		UpdatedAt:   user.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	affected, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func toDomain(row dbgen.User) domain.User {
	return domain.User{
		ID:          row.ID,
		DisplayName: row.DisplayName,
		AvatarURL:   row.AvatarUrl,
		CreatedAt:   row.CreatedAt.UTC(),
		UpdatedAt:   row.UpdatedAt.UTC(),
	}
}
