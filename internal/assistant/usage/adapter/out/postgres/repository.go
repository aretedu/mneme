package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/usage/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/assistant/usage/domain"
	"github.com/aretedu/mneme/internal/assistant/usage/usecase"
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

func (r *Repository) Total(ctx context.Context, day time.Time) (int64, error) {
	spent, err := r.queries.TotalOn(ctx, day)
	if err != nil {
		return 0, fmt.Errorf("select ai total: %w", err)
	}

	return spent, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	days, err := r.queries.DeleteUserUsage(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete ai usage: %w", err)
	}

	calls, err := r.queries.DeleteUserCalls(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete ai calls: %w", err)
	}

	return int(days + calls), nil
}

func (r *Repository) DeleteBefore(ctx context.Context, day time.Time) (int, error) {
	n, err := r.queries.DeleteUsageBefore(ctx, day)
	if err != nil {
		return 0, fmt.Errorf("delete old ai usage: %w", err)
	}

	totals, err := r.queries.DeleteTotalsBefore(ctx, day)
	if err != nil {
		return int(n), fmt.Errorf("delete old ai totals: %w", err)
	}

	return int(n + totals), nil
}

func (r *Repository) AddCall(ctx context.Context, c domain.Call) error {
	if err := r.queries.InsertCall(ctx, dbgen.InsertCallParams{
		ID: c.ID, UserID: c.UserID, At: c.At, Model: c.Model, Feature: c.Feature,
		InputTokens: int32(c.InputTokens), OutputTokens: int32(c.OutputTokens), Micros: c.Micros,
	}); err != nil {
		return fmt.Errorf("insert ai call: %w", err)
	}

	return nil
}

func (r *Repository) Calls(ctx context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.Call, error) {
	rows, err := r.queries.ListCalls(ctx, dbgen.ListCallsParams{UserID: userID, Before: before, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select ai calls: %w", err)
	}

	out := make([]domain.Call, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Call{
			ID: row.ID, UserID: row.UserID, At: row.At, Model: row.Model, Feature: row.Feature,
			InputTokens: int(row.InputTokens), OutputTokens: int(row.OutputTokens), Micros: row.Micros,
		})
	}

	return out, nil
}

func (r *Repository) Days(ctx context.Context, userID uuid.UUID, since time.Time) ([]domain.DayUsage, error) {
	rows, err := r.queries.ListDays(ctx, dbgen.ListDaysParams{UserID: userID, Since: since})
	if err != nil {
		return nil, fmt.Errorf("select ai days: %w", err)
	}

	out := make([]domain.DayUsage, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.DayUsage{Day: row.Day, Micros: row.SpentMicros})
	}

	return out, nil
}

func (r *Repository) Tokens(ctx context.Context, userID uuid.UUID, since time.Time) (domain.Tokens, error) {
	row, err := r.queries.TokenTotals(ctx, dbgen.TokenTotalsParams{UserID: userID, Since: since})
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("sum ai tokens: %w", err)
	}

	return domain.Tokens{Input: row.InputTokens, Output: row.OutputTokens}, nil
}

func (r *Repository) ResetDay(ctx context.Context, userID uuid.UUID, day time.Time) (int, error) {
	n, err := r.queries.DeleteUsageDay(ctx, dbgen.DeleteUsageDayParams{UserID: userID, Day: day})
	if err != nil {
		return 0, fmt.Errorf("reset ai usage: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteCallsBefore(ctx context.Context, at time.Time) (int, error) {
	n, err := r.queries.DeleteCallsBefore(ctx, at)
	if err != nil {
		return 0, fmt.Errorf("delete old ai calls: %w", err)
	}

	return int(n), nil
}
