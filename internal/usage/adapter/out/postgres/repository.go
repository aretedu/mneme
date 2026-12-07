package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/aretedu/mneme-assistant/internal/usage/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-assistant/internal/usage/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Add(ctx context.Context, userID uuid.UUID, day time.Time, micros int64) error {
	if err := r.queries.AddUsage(ctx, dbgen.AddUsageParams{UserID: userID, Day: day, Micros: micros}); err != nil {
		return fmt.Errorf("add ai usage: %w", err)
	}

	return nil
}

func (r *Repository) Spent(ctx context.Context, userID uuid.UUID, day time.Time) (int64, error) {
	spent, err := r.queries.SpentOn(ctx, dbgen.SpentOnParams{UserID: userID, Day: day})
	if err != nil {
		return 0, fmt.Errorf("select ai usage: %w", err)
	}

	return spent, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserUsage(ctx, userID)
	return int(n), err
}

func (r *Repository) DeleteBefore(ctx context.Context, day time.Time) (int, error) {
	n, err := r.queries.DeleteUsageBefore(ctx, day)
	return int(n), err
}
