package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-poetry/internal/stress/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-poetry/internal/stress/domain"
	"github.com/aretedu/mneme-poetry/internal/stress/usecase"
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

func (r *Repository) Lookup(ctx context.Context, words []string) (map[string]string, error) {
	rows, err := r.queries.LookupWords(ctx, words)
	if err != nil {
		return nil, fmt.Errorf("lookup stress: %w", err)
	}

	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Word] = row.Variants
	}

	return out, nil
}

func (r *Repository) Dictionary(ctx context.Context) (domain.Dictionary, bool, error) {
	row, err := r.queries.GetDictionary(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Dictionary{}, false, nil
	}

	if err != nil {
		return domain.Dictionary{}, false, fmt.Errorf("select stress dictionary: %w", err)
	}

	return domain.Dictionary{Digest: row.Digest, Words: int(row.Words), LoadedAt: row.LoadedAt}, true, nil
}

func (r *Repository) Replace(
	ctx context.Context, digest string, now time.Time, next func() ([]domain.Entry, error),
) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin stress load: %w", err)
	}

	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := r.queries.WithTx(tx)

	locked, err := q.TryLoadLock(ctx)
	if err != nil {
		return 0, fmt.Errorf("lock stress load: %w", err)
	}

	if !locked {
		return 0, domain.ErrLoading
	}

	if err := q.ClearLoad(ctx); err != nil {
		return 0, fmt.Errorf("clear stress load: %w", err)
	}

	for {
		batch, err := next()
		if err != nil {
			return 0, err
		}

		if len(batch) == 0 {
			break
		}

		rows := make([]dbgen.LoadWordsParams, 0, len(batch))
		for _, e := range batch {
			rows = append(rows, dbgen.LoadWordsParams{Word: e.Word, Variant: e.Variant})
		}

		if _, err := q.LoadWords(ctx, rows); err != nil {
			return 0, fmt.Errorf("copy stress words: %w", err)
		}
	}

	if err := q.ClearWords(ctx); err != nil {
		return 0, fmt.Errorf("clear stress words: %w", err)
	}

	words, err := q.PublishLoad(ctx)
	if err != nil {
		return 0, fmt.Errorf("publish stress words: %w", err)
	}

	params := dbgen.SaveDictionaryParams{Digest: digest, Words: int32(words), LoadedAt: now}
	if err := q.SaveDictionary(ctx, params); err != nil {
		return 0, fmt.Errorf("save stress dictionary: %w", err)
	}

	if err := q.ClearLoad(ctx); err != nil {
		return 0, fmt.Errorf("clear stress load: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit stress load: %w", err)
	}

	return int(words), nil
}
