package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-poetry/internal/learning/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-poetry/internal/learning/domain"
	"github.com/aretedu/mneme-poetry/internal/learning/usecase"
)

type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      DB
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db DB) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) ListPoem(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Progress, error) {
	rows, err := r.queries.ListPoemProgress(ctx, dbgen.ListPoemProgressParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return nil, fmt.Errorf("select poem progress: %w", err)
	}

	return toDomainList(rows), nil
}

func (r *Repository) ListUser(ctx context.Context, userID uuid.UUID) ([]domain.Progress, error) {
	rows, err := r.queries.ListUserProgress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select user progress: %w", err)
	}

	return toDomainList(rows), nil
}

func (r *Repository) Answer(
	ctx context.Context, userID, poemID uuid.UUID, key string, apply func(*domain.Progress) (usecase.Answer, error),
) (domain.Progress, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Progress{}, fmt.Errorf("begin answer: %w", err)
	}

	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	q := r.queries.WithTx(tx)
	if err := q.LockPoem(ctx, poemID); err != nil {
		return domain.Progress{}, fmt.Errorf("lock poem progress: %w", err)
	}

	progress := domain.NewProgress(userID, poemID, key)

	row, err := q.LockProgress(ctx, dbgen.LockProgressParams{UserID: userID, PoemID: poemID, StanzaKey: key})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return domain.Progress{}, fmt.Errorf("select progress: %w", err)
	default:
		progress = toDomain(row)
	}

	answer, err := apply(&progress)
	if err != nil {
		return domain.Progress{}, err
	}

	err = q.UpsertProgress(ctx, dbgen.UpsertProgressParams{
		UserID:       progress.UserID,
		PoemID:       progress.PoemID,
		StanzaKey:    progress.StanzaKey,
		Stage:        string(progress.Stage),
		Ease:         progress.Ease,
		IntervalDays: int32(progress.IntervalDays),
		Repetitions:  int32(progress.Repetitions),
		Lapses:       int32(progress.Lapses),
		DueAt:        progress.DueAt,
		ReviewedAt:   progress.ReviewedAt,
		UpdatedAt:    progress.UpdatedAt,
	})
	if err != nil {
		return domain.Progress{}, fmt.Errorf("save progress: %w", err)
	}

	err = q.InsertLog(ctx, dbgen.InsertLogParams{
		ID:         uuid.NewV7(),
		UserID:     userID,
		PoemID:     poemID,
		StanzaKey:  key,
		Stage:      answer.Stage,
		Grade:      int16(answer.Grade),
		AnsweredAt: answer.AnsweredAt,
	})
	if err != nil {
		return domain.Progress{}, fmt.Errorf("insert learning log: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Progress{}, fmt.Errorf("commit answer: %w", err)
	}

	return progress, nil
}

func (r *Repository) DeleteStale(ctx context.Context, userID, poemID uuid.UUID, keep []string) (int, error) {
	if keep == nil {
		keep = []string{}
	}

	n, err := r.queries.DeleteStaleProgress(
		ctx, dbgen.DeleteStaleProgressParams{UserID: userID, PoemID: poemID, Keep: keep},
	)
	if err != nil {
		return 0, fmt.Errorf("delete stale progress: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeletePoem(ctx context.Context, userID, poemID uuid.UUID) (int, error) {
	n, err := r.queries.DeletePoemProgress(ctx, dbgen.DeletePoemProgressParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return 0, fmt.Errorf("delete poem progress: %w", err)
	}

	if err := r.queries.DeletePoemLog(ctx, dbgen.DeletePoemLogParams{UserID: userID, PoemID: poemID}); err != nil {
		return 0, fmt.Errorf("delete poem log: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserProgress(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete user progress: %w", err)
	}

	if err := r.queries.DeleteUserLog(ctx, userID); err != nil {
		return 0, fmt.Errorf("delete user log: %w", err)
	}

	return int(n), nil
}

func toDomainList(rows []dbgen.StanzaProgress) []domain.Progress {
	out := make([]domain.Progress, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}

	return out
}

func toDomain(row dbgen.StanzaProgress) domain.Progress {
	stage, ok := domain.ParseStage(row.Stage)
	if !ok {
		stage = domain.StageRead
	}

	return domain.Progress{
		UserID:       row.UserID,
		PoemID:       row.PoemID,
		StanzaKey:    row.StanzaKey,
		Stage:        stage,
		Ease:         row.Ease,
		IntervalDays: int(row.IntervalDays),
		Repetitions:  int(row.Repetitions),
		Lapses:       int(row.Lapses),
		DueAt:        row.DueAt,
		ReviewedAt:   row.ReviewedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
