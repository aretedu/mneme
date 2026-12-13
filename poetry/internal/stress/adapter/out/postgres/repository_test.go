package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"
	"github.com/aretedu/mneme-poetry/internal/stress/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/stress/domain"
)

func batches(all ...[]domain.Entry) func() ([]domain.Entry, error) {
	i := 0

	return func() ([]domain.Entry, error) {
		if i >= len(all) {
			return nil, nil
		}

		i++

		return all[i-1], nil
	}
}

func TestStressRepositoryReplaceAndLookup(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_POETRY_TEST_DATABASE_URL", "stress", "migrations"))
	ctx := context.Background()
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

	_, ok, err := repo.Dictionary(ctx)
	require.NoError(t, err)
	require.False(t, ok)

	words, err := repo.Replace(ctx, "d1", now, batches(
		[]domain.Entry{{Word: "замок", Variant: "3"}, {Word: "замок", Variant: "1"}},
		[]domain.Entry{{Word: "старий", Variant: "4"}, {Word: "замок", Variant: "1"}},
	))
	require.NoError(t, err)
	require.Equal(t, 2, words)

	found, err := repo.Lookup(ctx, []string{"замок", "старий", "нема"})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"замок": "1;3", "старий": "4"}, found)

	words, err = repo.Replace(ctx, "d2", now, batches([]domain.Entry{{Word: "кобзар", Variant: "4"}}))
	require.NoError(t, err)
	require.Equal(t, 1, words)
	found, err = repo.Lookup(ctx, []string{"замок", "кобзар"})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"кобзар": "4"}, found)

	dict, ok, err := repo.Dictionary(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "d2", dict.Digest)
	require.Equal(t, 1, dict.Words)
}
