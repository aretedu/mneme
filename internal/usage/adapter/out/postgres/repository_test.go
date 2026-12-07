package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/usage/adapter/out/postgres"
	"github.com/aretedu/mneme-kit/pgtest"
)

func TestUsageRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_ASSISTANT_TEST_DATABASE_URL", "usage", "migrations"))
	ctx := context.Background()
	user, other := uuid.NewV7(), uuid.NewV7()
	today := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { require.NoError(t, repo.Add(ctx, user, today, 150)) })
	}

	wg.Wait()
	require.NoError(t, repo.Add(ctx, user, yesterday, 9000))
	require.NoError(t, repo.Add(ctx, other, today, 7))

	spent, err := repo.Spent(ctx, user, today)
	require.NoError(t, err)
	require.Equal(t, int64(3000), spent)
	spent, err = repo.Spent(ctx, uuid.NewV7(), today)
	require.NoError(t, err)
	require.Zero(t, spent)

	n, err := repo.DeleteBefore(ctx, today)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	n, err = repo.DeleteUser(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	spent, err = repo.Spent(ctx, other, today)
	require.NoError(t, err)
	require.Equal(t, int64(7), spent)
}
