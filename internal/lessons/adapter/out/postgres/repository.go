package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-audio/internal/lessons/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase"
)

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, job domain.Job) error {
	config, err := encodeConfig(job)
	if err != nil {
		return err
	}

	if err := r.queries.InsertJob(ctx, dbgen.InsertJobParams{
		ID:        job.ID,
		OwnerID:   job.OwnerID,
		Kind:      string(job.Kind),
		DeckID:    job.DeckID,
		Title:     job.Title,
		Config:    config,
		Status:    string(job.Status),
		CreatedAt: job.CreatedAt,
	}); err != nil {
		return fmt.Errorf("insert job: %w", err)
	}

	return nil
}

func (r *Repository) CountActive(ctx context.Context, ownerID uuid.UUID) (int, error) {
	n, err := r.queries.CountActiveJobs(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("count jobs: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Get(ctx context.Context, ownerID, id uuid.UUID) (domain.Job, error) {
	row, err := r.queries.GetJob(ctx, dbgen.GetJobParams{OwnerID: ownerID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Job{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Job{}, fmt.Errorf("select job: %w", err)
	}

	return toDomain(row)
}

func (r *Repository) List(ctx context.Context, ownerID uuid.UUID, limit int) ([]domain.Job, error) {
	rows, err := r.queries.ListJobs(ctx, dbgen.ListJobsParams{OwnerID: ownerID, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select jobs: %w", err)
	}

	out := make([]domain.Job, 0, len(rows))
	for _, row := range rows {
		job, err := toDomain(row)
		if err != nil {
			return nil, err
		}

		out = append(out, job)
	}

	return out, nil
}

func (r *Repository) Claim(ctx context.Context, now time.Time) (domain.Job, bool, error) {
	row, err := r.queries.ClaimJob(ctx, now)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Job{}, false, nil
	}

	if err != nil {
		return domain.Job{}, false, fmt.Errorf("claim job: %w", err)
	}

	job, err := toDomain(row)

	return job, err == nil, err
}

func (r *Repository) Requeue(ctx context.Context, now time.Time) (int, error) {
	n, err := r.queries.RequeueRunning(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("requeue jobs: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Progress(ctx context.Context, id uuid.UUID, progress int, now time.Time) error {
	if err := r.queries.SetProgress(ctx, dbgen.SetProgressParams{ID: id, Progress: int32(progress), UpdatedAt: now}); err != nil {
		return fmt.Errorf("update progress: %w", err)
	}

	return nil
}

func (r *Repository) Finish(ctx context.Context, job domain.Job, now time.Time) error {
	cards := job.Cards
	if cards == nil {
		cards = []domain.LessonCard{}
	}

	encoded, err := json.Marshal(cards)
	if err != nil {
		return fmt.Errorf("encode job cards: %w", err)
	}

	if _, err := r.queries.FinishJob(ctx, dbgen.FinishJobParams{
		Status:     string(job.Status),
		Progress:   int32(job.Progress),
		FileID:     job.FileID,
		DurationMs: job.DurationMs,
		Error:      job.Error,
		Title:      job.Title,
		Cards:      encoded,
		Now:        now,
		ID:         job.ID,
	}); err != nil {
		return fmt.Errorf("finish job: %w", err)
	}

	return nil
}

func (r *Repository) Cancel(ctx context.Context, ownerID, id uuid.UUID, now time.Time) (bool, error) {
	n, err := r.queries.CancelJob(ctx, dbgen.CancelJobParams{OwnerID: ownerID, ID: id, UpdatedAt: now})
	if err != nil {
		return false, fmt.Errorf("cancel job: %w", err)
	}

	return n > 0, nil
}

func (r *Repository) Delete(ctx context.Context, ownerID, id uuid.UUID) (bool, error) {
	n, err := r.queries.DeleteJob(ctx, dbgen.DeleteJobParams{OwnerID: ownerID, ID: id})
	if err != nil {
		return false, fmt.Errorf("delete job: %w", err)
	}

	return n > 0, nil
}

func (r *Repository) ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID, now time.Time) (int, error) {
	n, err := r.queries.ReleaseJobFiles(ctx, dbgen.ReleaseJobFilesParams{Now: now, OwnerID: ownerID, FileIds: fileIDs})
	if err != nil {
		return 0, fmt.Errorf("release job files: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteOwner(ctx context.Context, ownerID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteOwnerJobs(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("delete jobs: %w", err)
	}

	return int(n), nil
}

func encodeConfig(job domain.Job) ([]byte, error) {
	var v any

	switch job.Kind {
	case domain.KindLesson:
		v = job.Script
	default:
		return nil, fmt.Errorf("unknown job kind %q", job.Kind)
	}

	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode job config: %w", err)
	}

	return data, nil
}

func toDomain(row dbgen.Job) (domain.Job, error) {
	job := domain.Job{
		ID:         row.ID,
		OwnerID:    row.OwnerID,
		Kind:       domain.Kind(row.Kind),
		DeckID:     row.DeckID,
		Title:      row.Title,
		Status:     domain.Status(row.Status),
		Progress:   int(row.Progress),
		FileID:     row.FileID,
		DurationMs: row.DurationMs,
		Error:      row.Error,
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
		StartedAt:  utc(row.StartedAt),
		FinishedAt: utc(row.FinishedAt),
	}
	if err := json.Unmarshal(row.Cards, &job.Cards); err != nil {
		return domain.Job{}, fmt.Errorf("decode job cards: %w", err)
	}

	switch job.Kind {
	case domain.KindLesson:
		var script domain.Script
		if err := json.Unmarshal(row.Config, &script); err != nil {
			return domain.Job{}, fmt.Errorf("decode lesson script: %w", err)
		}

		job.Script = &script
	}

	return job, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	v := t.UTC()

	return &v
}
