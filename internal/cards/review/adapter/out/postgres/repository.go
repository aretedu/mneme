package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme/internal/cards/review/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/cards/review/domain"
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
	rows, err := r.queries.ListReviewStatesByCards(ctx, dbgen.ListReviewStatesByCardsParams{
		UserID: userID, CardIds: cardIDs,
	})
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
		return record(ctx, q, state, entry)
	})
}

func record(ctx context.Context, q *dbgen.Queries, state domain.State, entry domain.LogEntry) error {
	if err := upsertState(ctx, q, state); err != nil {
		return err
	}

	err := q.InsertReviewLog(ctx, dbgen.InsertReviewLogParams{
		ID:                   entry.ID,
		UserID:               entry.UserID,
		CardID:               entry.CardID,
		Grade:                int16(entry.Grade),
		WasNew:               entry.WasNew,
		PreviousIntervalDays: int32(entry.PreviousIntervalDays),
		IntervalDays:         int32(entry.IntervalDays),
		Ease:                 entry.Ease,
		ReviewedAt:           entry.ReviewedAt,
		Algorithm:            string(entry.Algorithm),
		Stability:            entry.Stability,
		Difficulty:           entry.Difficulty,
	})
	if err != nil {
		return fmt.Errorf("insert review log: %w", err)
	}

	return nil
}

func upsertState(ctx context.Context, q *dbgen.Queries, state domain.State) error {
	err := q.UpsertReviewState(ctx, dbgen.UpsertReviewStateParams{
		UserID:       state.UserID,
		CardID:       state.CardID,
		Ease:         state.Ease,
		IntervalDays: int32(state.IntervalDays),
		Repetitions:  int32(state.Repetitions),
		Lapses:       int32(state.Lapses),
		DueAt:        state.DueAt,
		ReviewedAt:   state.ReviewedAt,
		Stability:    state.Stability,
		Difficulty:   state.Difficulty,
		Streak:       int32(state.Streak),
		Reviews:      int32(state.Reviews),
		RetiredAt:    optionalTime(state.RetiredAt),
	})
	if err != nil {
		return fmt.Errorf("upsert review state: %w", err)
	}

	return nil
}

func (r *Repository) Restore(ctx context.Context, userID, cardID uuid.UUID) (bool, error) {
	n, err := r.queries.RestoreReviewState(ctx, dbgen.RestoreReviewStateParams{UserID: userID, CardID: cardID})
	if err != nil {
		return false, fmt.Errorf("restore review state: %w", err)
	}

	return n > 0, nil
}

func (r *Repository) Settings(ctx context.Context, userID, deckID uuid.UUID) (domain.Settings, bool, error) {
	row, err := r.queries.GetReviewSettings(ctx, dbgen.GetReviewSettingsParams{UserID: userID, DeckID: deckID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Settings{}, false, nil
	}

	if err != nil {
		return domain.Settings{}, false, fmt.Errorf("select review settings: %w", err)
	}

	return domain.Settings{
		Algorithm: domain.Algorithm(row.Algorithm), RetireAfter: int(row.RetireAfter), Retention: row.Retention,
	}, true, nil
}

func (r *Repository) SaveSettings(
	ctx context.Context, userID, deckID uuid.UUID, settings domain.Settings, at time.Time,
) error {
	err := r.queries.UpsertReviewSettings(ctx, dbgen.UpsertReviewSettingsParams{
		UserID:      userID,
		DeckID:      deckID,
		Algorithm:   string(settings.Algorithm),
		RetireAfter: int32(settings.RetireAfter),
		Retention:   settings.Retention,
		UpdatedAt:   at,
	})
	if err != nil {
		return fmt.Errorf("upsert review settings: %w", err)
	}

	return nil
}

func (r *Repository) DeleteSettings(ctx context.Context, userID, deckID uuid.UUID) error {
	if err := r.queries.DeleteReviewSettings(ctx, dbgen.DeleteReviewSettingsParams{
		UserID: userID, DeckID: deckID,
	}); err != nil {
		return fmt.Errorf("delete review settings: %w", err)
	}

	return nil
}

func (r *Repository) DeleteByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		if err := q.DeleteReviewStatesByCards(ctx, dbgen.DeleteReviewStatesByCardsParams{
			UserID: userID, CardIds: cardIDs,
		}); err != nil {
			return fmt.Errorf("delete review states: %w", err)
		}

		if err := q.DeleteReviewLogByCards(ctx, dbgen.DeleteReviewLogByCardsParams{
			UserID: userID, CardIds: cardIDs,
		}); err != nil {
			return fmt.Errorf("delete review log: %w", err)
		}

		return nil
	})
}

func (r *Repository) CountIntroduced(
	ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID, since time.Time,
) (int, error) {
	n, err := r.queries.CountIntroducedSince(ctx, dbgen.CountIntroducedSinceParams{
		UserID: userID, Since: since, CardIds: cardIDs,
	})
	if err != nil {
		return 0, fmt.Errorf("count introduced cards: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Daily(
	ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID, since time.Time, loc *time.Location,
) ([]domain.DayStats, error) {
	if cardIDs != nil && len(cardIDs) == 0 {
		return []domain.DayStats{}, nil
	}

	rows, err := r.queries.DailyReviewStats(ctx, dbgen.DailyReviewStatsParams{
		UserID:   userID,
		TimeZone: loc.String(),
		Since:    since,
		CardIds:  cardIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("select daily review stats: %w", err)
	}

	days := make([]domain.DayStats, 0, len(rows))
	for _, row := range rows {
		day, err := time.ParseInLocation(time.DateOnly, row.Day, loc)
		if err != nil {
			return nil, fmt.Errorf("parse review day %q: %w", row.Day, err)
		}

		days = append(days, domain.DayStats{
			Day:           day,
			Reviews:       int(row.Reviews),
			Again:         int(row.Again),
			NewCards:      int(row.NewCards),
			MatureReviews: int(row.MatureReviews),
			MatureAgain:   int(row.MatureAgain),
		})
	}

	return days, nil
}

func (r *Repository) Log(
	ctx context.Context, userID uuid.UUID, before time.Time, limit int,
) ([]domain.LogEntry, error) {
	rows, err := r.queries.ListReviewLog(ctx, dbgen.ListReviewLogParams{
		UserID: userID, Before: before, RowLimit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("select review log: %w", err)
	}

	entries := make([]domain.LogEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, domain.LogEntry{
			ID:                   row.ID,
			UserID:               row.UserID,
			CardID:               row.CardID,
			Grade:                domain.Grade(row.Grade),
			WasNew:               row.WasNew,
			PreviousIntervalDays: int(row.PreviousIntervalDays),
			IntervalDays:         int(row.IntervalDays),
			Ease:                 row.Ease,
			Algorithm:            domain.Algorithm(row.Algorithm),
			Stability:            row.Stability,
			Difficulty:           row.Difficulty,
			ReviewedAt:           row.ReviewedAt.UTC(),
		})
	}

	return entries, nil
}

func (r *Repository) Totals(ctx context.Context, userID uuid.UUID) (int64, time.Time, error) {
	row, err := r.queries.ReviewTotals(ctx, userID)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("select review totals: %w", err)
	}

	if row.Total == 0 {
		return 0, time.Time{}, nil
	}

	return row.Total, row.LastReviewedAt.UTC(), nil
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
		Stability:    row.Stability,
		Difficulty:   row.Difficulty,
		Streak:       int(row.Streak),
		Reviews:      int(row.Reviews),
		DueAt:        row.DueAt.UTC(),
		ReviewedAt:   row.ReviewedAt.UTC(),
		RetiredAt:    valueTime(row.RetiredAt),
	}
}

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}

	return &t
}

func valueTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}

	return t.UTC()
}
