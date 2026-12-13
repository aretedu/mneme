package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-poetry/internal/recordings/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, rec domain.Recording) error {
	err := r.queries.InsertRecording(ctx, dbgen.InsertRecordingParams{
		ID:          rec.ID,
		UserID:      rec.UserID,
		PoemID:      rec.PoemID,
		StanzaKey:   rec.StanzaKey,
		FileID:      rec.FileID,
		ContentType: rec.ContentType,
		Size:        rec.Size,
		DurationMs:  int32(rec.DurationMs),
		CreatedAt:   rec.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert recording: %w", err)
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Recording, error) {
	row, err := r.queries.GetRecording(ctx, dbgen.GetRecordingParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Recording{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Recording{}, fmt.Errorf("select recording: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Recording, error) {
	rows, err := r.queries.ListRecordings(ctx, dbgen.ListRecordingsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return nil, fmt.Errorf("select recordings: %w", err)
	}

	out := make([]domain.Recording, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}

	return out, nil
}

func (r *Repository) Count(ctx context.Context, userID, poemID uuid.UUID) (int, error) {
	n, err := r.queries.CountRecordings(ctx, dbgen.CountRecordingsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return 0, fmt.Errorf("count recordings: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeleteRecording(ctx, dbgen.DeleteRecordingParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete recording: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeletePoem(ctx context.Context, userID, poemID uuid.UUID) ([]uuid.UUID, error) {
	files, err := r.queries.DeletePoemRecordings(ctx, dbgen.DeletePoemRecordingsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return nil, fmt.Errorf("delete poem recordings: %w", err)
	}

	return files, nil
}

func (r *Repository) DeleteByFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	n, err := r.queries.DeleteRecordingsByFiles(
		ctx, dbgen.DeleteRecordingsByFilesParams{UserID: userID, FileIds: fileIDs},
	)
	if err != nil {
		return 0, fmt.Errorf("delete recordings by files: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserRecordings(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete user recordings: %w", err)
	}

	return int(n), nil
}

func toDomain(row dbgen.Recording) domain.Recording {
	return domain.Recording{
		ID:          row.ID,
		UserID:      row.UserID,
		PoemID:      row.PoemID,
		StanzaKey:   row.StanzaKey,
		FileID:      row.FileID,
		ContentType: row.ContentType,
		Size:        row.Size,
		DurationMs:  int(row.DurationMs),
		CreatedAt:   row.CreatedAt,
	}
}
