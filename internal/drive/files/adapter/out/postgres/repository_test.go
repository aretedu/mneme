package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/drive/files/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
	"github.com/aretedu/mneme/kit/pgtest"
)

const (
	testDatabaseURLEnv = "MNEME_FILES_TEST_DATABASE_URL"
	quota              = 100
)

var base = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

func newRepository(t *testing.T) (*postgres.Repository, *pgxpool.Pool) {
	t.Helper()
	pool := pgtest.New(t, testDatabaseURLEnv, "files", "migrations")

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

func TestQuotaOverride(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := context.Background()
	owner := uuid.NewV7()

	override, err := repo.QuotaOverride(ctx, owner)
	require.NoError(t, err)
	require.Nil(t, override)

	big := int64(1000)
	require.NoError(t, repo.SetQuotaOverride(ctx, owner, &big, base))

	override, err = repo.QuotaOverride(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, &big, override)

	usage, err := repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.EqualValues(t, 1000, usage.QuotaBytes)

	require.NoError(t, repo.Insert(ctx, newFile(owner, 500, base), quota))

	require.NoError(t, repo.SetQuotaOverride(ctx, owner, nil, base.Add(time.Minute)))

	override, err = repo.QuotaOverride(ctx, owner)
	require.NoError(t, err)
	require.Nil(t, override)

	usage, err = repo.Usage(ctx, owner, quota)
	require.NoError(t, err)
	require.EqualValues(t, 500, usage.UsedBytes)
	require.EqualValues(t, quota, usage.QuotaBytes)
}
