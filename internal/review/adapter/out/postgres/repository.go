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

func (r *Repository) Record(ctx context.Context, state domain.State, entry domain.LogEntry) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		err := q.UpsertReviewState(ctx, dbgen.UpsertReviewStateParams{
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

		err = q.InsertReviewLog(ctx, dbgen.InsertReviewLogParams{
			ID:                   entry.ID,
			UserID:               entry.UserID,
			CardID:               entry.CardID,
			Grade:                int16(entry.Grade),
			WasNew:               entry.WasNew,
			PreviousIntervalDays: int32(entry.PreviousIntervalDays),
			IntervalDays:         int32(entry.IntervalDays),
			Ease:                 entry.Ease,
			ReviewedAt:           entry.ReviewedAt,
		})
		if err != nil {
			return fmt.Errorf("insert review log: %w", err)
		}
		return nil
	})
}

func (r *Repository) DeleteByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		if err := q.DeleteReviewStatesByCards(ctx, dbgen.DeleteReviewStatesByCardsParams{UserID: userID, CardIds: cardIDs}); err != nil {
			return fmt.Errorf("delete review states: %w", err)
		}
		if err := q.DeleteReviewLogByCards(ctx, dbgen.DeleteReviewLogByCardsParams{UserID: userID, CardIds: cardIDs}); err != nil {
			return fmt.Errorf("delete review log: %w", err)
		}
		return nil
	})
}

func (r *Repository) inTx(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(r.queries.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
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
