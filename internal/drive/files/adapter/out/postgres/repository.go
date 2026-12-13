package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	dbgen "github.com/aretedu/mneme/internal/drive/files/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
)

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      Querier
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, file domain.File, planQuota int64) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		quota := dbgen.EnsureQuotaParams{OwnerID: file.OwnerID, UpdatedAt: file.CreatedAt}
		if err := q.EnsureQuota(ctx, quota); err != nil {
			return fmt.Errorf("ensure quota: %w", err)
		}

		reserved, err := q.ReserveSpace(ctx, dbgen.ReserveSpaceParams{
			Size:      file.Size,
			UpdatedAt: file.CreatedAt,
			OwnerID:   file.OwnerID,
			PlanQuota: planQuota,
		})
		if err != nil {
			return fmt.Errorf("reserve space: %w", err)
		}

		if reserved == 0 {
			usage, err := q.GetUsage(ctx, dbgen.GetUsageParams{PlanQuota: planQuota, OwnerID: file.OwnerID})
			if err != nil {
				return fmt.Errorf("read usage: %w", err)
			}

			return &domain.QuotaError{Used: usage.UsedBytes, Quota: usage.QuotaBytes, Need: file.Size}
		}

		if err := q.InsertFile(ctx, dbgen.InsertFileParams{
			ID:          file.ID,
			OwnerID:     file.OwnerID,
			Service:     file.Service,
			Name:        file.Name,
			ContentType: file.ContentType,
			SizeBytes:   file.Size,
			ObjectKey:   file.ObjectKey,
			CreatedAt:   file.CreatedAt,
		}); err != nil {
			return fmt.Errorf("insert file: %w", err)
		}

		return nil
	})
}

func (r *Repository) Get(ctx context.Context, ownerID, fileID uuid.UUID) (domain.File, error) {
	row, err := r.queries.GetFile(ctx, dbgen.GetFileParams{OwnerID: ownerID, ID: fileID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.File{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.File{}, fmt.Errorf("select file: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, ownerID uuid.UUID, q usecase.ListQuery) ([]domain.File, error) {
	var (
		rows []dbgen.File
		err  error
	)

	limit, offset := int32(q.Limit), int32(q.Offset)
	if q.Sort == usecase.SortSize {
		rows, err = r.queries.ListFilesBySize(ctx, dbgen.ListFilesBySizeParams{
			OwnerID: ownerID, Limit: limit, Offset: offset,
		})
	} else {
		rows, err = r.queries.ListFilesRecent(ctx, dbgen.ListFilesRecentParams{
			OwnerID: ownerID, Limit: limit, Offset: offset,
		})
	}

	if err != nil {
		return nil, fmt.Errorf("select files: %w", err)
	}

	return toDomainAll(rows), nil
}

func (r *Repository) Usage(ctx context.Context, ownerID uuid.UUID, planQuota int64) (domain.Usage, error) {
	row, err := r.queries.GetUsage(ctx, dbgen.GetUsageParams{PlanQuota: planQuota, OwnerID: ownerID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Usage{QuotaBytes: planQuota}, nil
	}

	if err != nil {
		return domain.Usage{}, fmt.Errorf("select usage: %w", err)
	}

	return domain.Usage{UsedBytes: row.UsedBytes, QuotaBytes: row.QuotaBytes, Files: row.FileCount}, nil
}

func (r *Repository) Delete(
	ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID, at time.Time,
) ([]domain.File, error) {
	var deleted []domain.File
	err := r.inTx(ctx, func(q *dbgen.Queries) error {
		rows, err := q.DeleteFiles(ctx, dbgen.DeleteFilesParams{OwnerID: ownerID, Ids: fileIDs})
		if err != nil {
			return fmt.Errorf("delete files: %w", err)
		}

		deleted = toDomainAll(rows)
		if len(deleted) == 0 {
			return nil
		}

		var size int64
		for _, f := range deleted {
			size += f.Size
		}

		release := dbgen.ReleaseSpaceParams{
			Size: size, Files: int64(len(deleted)), UpdatedAt: at, OwnerID: ownerID,
		}
		if err := q.ReleaseSpace(ctx, release); err != nil {
			return fmt.Errorf("release space: %w", err)
		}

		return nil
	})

	return deleted, err
}

func (r *Repository) DeleteOwner(ctx context.Context, ownerID uuid.UUID) ([]domain.File, error) {
	var deleted []domain.File
	err := r.inTx(ctx, func(q *dbgen.Queries) error {
		rows, err := q.DeleteOwnerFiles(ctx, ownerID)
		if err != nil {
			return fmt.Errorf("delete owner files: %w", err)
		}

		deleted = toDomainAll(rows)

		if err := q.DeleteQuota(ctx, ownerID); err != nil {
			return fmt.Errorf("delete quota: %w", err)
		}

		return nil
	})

	return deleted, err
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

func toDomainAll(rows []dbgen.File) []domain.File {
	out := make([]domain.File, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}

	return out
}

func toDomain(row dbgen.File) domain.File {
	return domain.File{
		ID:          row.ID,
		OwnerID:     row.OwnerID,
		Service:     row.Service,
		Name:        row.Name,
		ContentType: row.ContentType,
		Size:        row.SizeBytes,
		ObjectKey:   row.ObjectKey,
		CreatedAt:   row.CreatedAt.UTC(),
	}
}

func (r *Repository) QuotaOverride(ctx context.Context, ownerID uuid.UUID) (*int64, error) {
	value, err := r.queries.GetQuotaOverride(ctx, ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("select quota override: %w", err)
	}

	if !value.Valid {
		return nil, nil
	}

	return &value.Int64, nil
}

func (r *Repository) SetQuotaOverride(ctx context.Context, ownerID uuid.UUID, quota *int64, at time.Time) error {
	value := pgtype.Int8{}
	if quota != nil {
		value = pgtype.Int8{Int64: *quota, Valid: true}
	}

	if err := r.queries.SetQuotaOverride(ctx, dbgen.SetQuotaOverrideParams{
		OwnerID: ownerID, QuotaBytes: value, UpdatedAt: at,
	}); err != nil {
		return fmt.Errorf("update quota override: %w", err)
	}

	return nil
}
