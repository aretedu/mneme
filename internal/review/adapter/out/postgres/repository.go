package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/dev/anki/internal/review/adapter/out/postgres/sqlc"
	"github.com/dev/anki/internal/review/domain"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Find(ctx context.Context, userID, cardID uuid.UUID) (domain.State, bool, error) {
	row, err := r.queries.GetReviewState(ctx, dbgen.GetReviewStateParams{UserID: userID, CardID: cardID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.State{}, false, nil
	}
	if err != nil {
		return domain.State{}, false, fmt.Errorf("select review state: %w", err)
	}
	return toDomain(row), true, nil
}

func (r *Repository) ListByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) ([]domain.State, error) {
	rows, err := r.queries.ListReviewStatesByCards(ctx, dbgen.ListReviewStatesByCardsParams{UserID: userID, CardIds: cardIDs})
	if err != nil {
		return nil, fmt.Errorf("select review states: %w", err)
	}

	states := make([]domain.State, 0, len(rows))
	for _, row := range rows {
		states = append(states, toDomain(row))
	}
	return states, nil
}

func (r *Repository) Save(ctx context.Context, state domain.State) error {
	err := r.queries.UpsertReviewState(ctx, dbgen.UpsertReviewStateParams{
		UserID:       state.UserID,
		CardID:       state.CardID,
		Ease:         state.Ease,
		IntervalDays: int32(state.IntervalDays),
		Repetitions:  int32(state.Repetitions),
		Lapses:       int32(state.Lapses),
		DueAt:        state.DueAt,
		ReviewedAt:   state.ReviewedAt,
	})
	if err != nil {
		return fmt.Errorf("upsert review state: %w", err)
	}
	return nil
}

func (r *Repository) DeleteByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	err := r.queries.DeleteReviewStatesByCards(ctx, dbgen.DeleteReviewStatesByCardsParams{UserID: userID, CardIds: cardIDs})
	if err != nil {
		return fmt.Errorf("delete review states: %w", err)
	}
	return nil
}

func toDomain(row dbgen.ReviewState) domain.State {
	return domain.State{
		UserID:       row.UserID,
		CardID:       row.CardID,
		Ease:         row.Ease,
		IntervalDays: int(row.IntervalDays),
		Repetitions:  int(row.Repetitions),
		Lapses:       int(row.Lapses),
		DueAt:        row.DueAt.UTC(),
		ReviewedAt:   row.ReviewedAt.UTC(),
	}
}
