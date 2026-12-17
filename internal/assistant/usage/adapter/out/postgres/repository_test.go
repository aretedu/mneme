package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/usage/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/assistant/usage/domain"
	"github.com/aretedu/mneme/kit/pgtest"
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

	total, err := repo.Total(ctx, today)
	require.NoError(t, err)
	require.Equal(t, int64(3007), total)

	n, err := repo.DeleteBefore(ctx, today)
	require.NoError(t, err)
	require.Equal(t, 2, n)
	total, err = repo.Total(ctx, yesterday)
	require.NoError(t, err)
	require.Zero(t, total)
	n, err = repo.DeleteUser(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	total, err = repo.Total(ctx, today)
	require.NoError(t, err)
	require.Equal(t, int64(3007), total, "the total outlives the account")
	spent, err = repo.Spent(ctx, other, today)
	require.NoError(t, err)
	require.Equal(t, int64(7), spent)
}

func TestCallsRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_ASSISTANT_TEST_DATABASE_URL", "usage", "migrations"))
	ctx := context.Background()
	user := uuid.NewV7()
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

	for i := range 3 {
		require.NoError(t, repo.AddCall(ctx, domain.Call{
			ID: uuid.NewV7(), UserID: user, At: at.Add(time.Duration(i) * time.Minute), Model: "jev", Feature: "jev",
			InputTokens: 100, OutputTokens: 10, Micros: 5,
		}))
	}

	require.NoError(t, repo.Add(ctx, user, at.Truncate(24*time.Hour), 42))

	calls, err := repo.Calls(ctx, user, at.Add(2*time.Minute), 10)
	require.NoError(t, err)
	require.Len(t, calls, 2)
	require.True(t, calls[0].At.After(calls[1].At))

	tokens, err := repo.Tokens(ctx, user, at)
	require.NoError(t, err)
	require.Equal(t, domain.Tokens{Input: 300, Output: 30}, tokens)

	days, err := repo.Days(ctx, user, at.AddDate(0, 0, -7))
	require.NoError(t, err)
	require.Len(t, days, 1)

	n, err := repo.ResetDay(ctx, user, at.Truncate(24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	n, err = repo.DeleteCallsBefore(ctx, at.Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	n, err = repo.DeleteUser(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 2, n)
}
