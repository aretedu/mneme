package postgres_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-drive/internal/files/adapter/out/postgres"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
)

const (
	testDatabaseURLEnv = "MNEME_FILES_TEST_DATABASE_URL"
	quota              = 100
)

var base = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

func newRepository(t *testing.T) (*postgres.Repository, *pgxpool.Pool) {
	t.Helper()
	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("%s is not set", testDatabaseURLEnv)
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)
	schema := "files_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	if err != nil {
		admin.Close()
	}
	require.NoError(t, err)
	t.Cleanup(func() {
		_, dropErr := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
		require.NoError(t, dropErr)
	})

	cfg, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = 20
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	migrations, err := filepath.Glob("migrations/*.up.sql")
	require.NoError(t, err)
	require.NotEmpty(t, migrations)
	for _, file := range migrations {
		migration, err := os.ReadFile(file)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(migration))
		require.NoError(t, err, file)
	}
	return postgres.NewRepository(pool), pool
}

func newFile(owner uuid.UUID, size int64, at time.Time) domain.File {
	id := uuid.NewV7()
	return domain.File{ID: id, OwnerID: owner, Service: "cards", Name: "f", ContentType: "image/png", Size: size, ObjectKey: domain.ObjectKey(owner, id), CreatedAt: at}
}

func TestInsertListUsageDelete(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := context.Background()
	owner, other := uuid.NewV7(), uuid.NewV7()

	usage, err := repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, domain.Usage{QuotaBytes: quota}, usage)

	small := newFile(owner, 10, base)
	big := newFile(owner, 60, base.Add(time.Minute))
	require.NoError(t, repo.Insert(ctx, small, quota))
	require.NoError(t, repo.Insert(ctx, big, quota))
	require.NoError(t, repo.Insert(ctx, newFile(other, 5, base), quota))

	err = repo.Insert(ctx, newFile(owner, 31, base), quota)
	var quotaErr *domain.QuotaError
	require.ErrorAs(t, err, &quotaErr)
	require.Equal(t, &domain.QuotaError{Used: 70, Quota: quota, Need: 31}, quotaErr)

	usage, err = repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, domain.Usage{UsedBytes: 70, QuotaBytes: quota, Files: 2}, usage)

	recent, err := repo.List(ctx, owner, usecase.ListQuery{Sort: usecase.SortRecent, Limit: 10})
	require.NoError(t, err)
	require.Equal(t, []domain.File{big, small}, recent)
	bySize, err := repo.List(ctx, owner, usecase.ListQuery{Sort: usecase.SortSize, Limit: 1, Offset: 1})
	require.NoError(t, err)
	require.Equal(t, []domain.File{small}, bySize)

	_, err = repo.Get(ctx, other, small.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	deleted, err := repo.Delete(ctx, owner, []uuid.UUID{big.ID, uuid.NewV7()}, base.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, []domain.File{big}, deleted)
	usage, err = repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, domain.Usage{UsedBytes: 10, QuotaBytes: quota, Files: 1}, usage)

	deleted, err = repo.Delete(ctx, other, []uuid.UUID{small.ID}, base)
	require.NoError(t, err)
	require.Empty(t, deleted)
}

func TestPerUserQuotaOverridesDefault(t *testing.T) {
	repo, pool := newRepository(t)
	ctx := context.Background()
	owner := uuid.NewV7()
	require.NoError(t, repo.Insert(ctx, newFile(owner, 10, base), quota))
	_, err := pool.Exec(ctx, "UPDATE quotas SET quota_bytes = 1000 WHERE owner_id = $1", owner)
	require.NoError(t, err)

	require.NoError(t, repo.Insert(ctx, newFile(owner, 500, base), quota))

	usage, err := repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, int64(1000), usage.QuotaBytes)
}

func TestConcurrentInsertsNeverExceedQuota(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := context.Background()
	owner := uuid.NewV7()

	var wg sync.WaitGroup
	results := make(chan error, 30)
	for range 30 {
		wg.Go(func() { results <- repo.Insert(ctx, newFile(owner, 7, base), quota) })
	}
	wg.Wait()
	close(results)

	stored := 0
	for err := range results {
		if err == nil {
			stored++
			continue
		}
		require.ErrorIs(t, err, domain.ErrQuotaExceeded)
	}
	require.Equal(t, quota/7, stored)
	usage, err := repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, int64(stored*7), usage.UsedBytes)
	require.Equal(t, int64(stored), usage.Files)
}

func TestDeleteOwner(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := context.Background()
	owner, other := uuid.NewV7(), uuid.NewV7()
	require.NoError(t, repo.Insert(ctx, newFile(owner, 10, base), quota))
	require.NoError(t, repo.Insert(ctx, newFile(owner, 20, base), quota))
	keep := newFile(other, 5, base)
	require.NoError(t, repo.Insert(ctx, keep, quota))

	deleted, err := repo.DeleteOwner(ctx, owner)

	require.NoError(t, err)
	require.Len(t, deleted, 2)
	usage, err := repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.Equal(t, domain.Usage{QuotaBytes: quota}, usage)
	got, err := repo.Get(ctx, other, keep.ID)
	require.NoError(t, err)
	require.Equal(t, keep, got)
}
