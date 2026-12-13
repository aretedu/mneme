package postgres_test

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/postgres"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
	"github.com/aretedu/mneme-kit/pgtest"
)

func speech(n int, freq float64) usecase.Audio {
	samples := make([]float32, n)
	for i := range samples {
		samples[i] = float32(0.5 * math.Sin(2*math.Pi*freq*float64(i)/22050))
	}

	return usecase.Audio{Samples: samples, Rate: 22050}
}

func key(c string) string {
	return strings.Repeat(c, 64)
}

func TestChunksRoundTripAndTouch(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner := uuid.NewV7()
	in := speech(22050, 220)

	_, ok, err := repo.GetChunk(ctx, owner, key("a"), base)
	require.NoError(t, err)
	require.False(t, ok)

	require.NoError(t, repo.PutChunk(ctx, owner, key("a"), in, base, 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("a"), in, base.Add(time.Minute), 1<<20))
	got, ok, err := repo.GetChunk(ctx, owner, key("a"), base.Add(time.Hour))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, in.Rate, got.Rate)
	require.Len(t, got.Samples, len(in.Samples))

	for i := range in.Samples {
		require.InDelta(t, in.Samples[i], got.Samples[i], 1.0/math.MaxInt16)
	}

	_, ok, err = repo.GetChunk(ctx, uuid.NewV7(), key("a"), base)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestChunksEvictLeastRecentlyUsedOverBudget(t *testing.T) {
	pool := pgtest.New(t, testDatabaseURLEnv, "audio", "migrations")
	repo := postgres.NewRepository(pool)
	ctx := context.Background()
	owner, other := uuid.NewV7(), uuid.NewV7()

	require.NoError(t, repo.PutChunk(ctx, other, key("o"), speech(22050, 300), base, 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("a"), speech(22050, 220), base, 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("b"), speech(22050, 330), base.Add(time.Minute), 1<<20))
	_, ok, err := repo.GetChunk(ctx, owner, key("a"), base.Add(2*time.Minute))
	require.NoError(t, err)
	require.True(t, ok)

	require.NoError(t, repo.PutChunk(ctx, owner, key("c"), speech(22050, 440), base.Add(3*time.Minute), 1))

	for k, want := range map[string]bool{key("a"): false, key("b"): false, key("c"): false} {
		_, ok, err := repo.GetChunk(ctx, owner, k, base.Add(4*time.Minute))
		require.NoError(t, err)
		require.Equal(t, want, ok)
	}

	require.NoError(t, repo.PutChunk(ctx, owner, key("a"), speech(22050, 220), base.Add(5*time.Minute), 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("b"), speech(22050, 330), base.Add(6*time.Minute), 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("c"), speech(22050, 440), base.Add(7*time.Minute), 1<<20))
	_, ok, err = repo.GetChunk(ctx, owner, key("a"), base.Add(8*time.Minute))
	require.NoError(t, err)
	require.True(t, ok)

	var budget int64
	require.NoError(t, pool.QueryRow(ctx, "SELECT sum(size_bytes) FROM chunks WHERE owner_id = $1", owner).Scan(&budget))
	require.NoError(t, repo.PutChunk(ctx, owner, key("d"), speech(22050, 330), base.Add(9*time.Minute), budget))

	kept := map[string]bool{}

	for _, k := range []string{key("a"), key("b"), key("c"), key("d")} {
		_, ok, err := repo.GetChunk(ctx, owner, k, base.Add(10*time.Minute))
		require.NoError(t, err)
		kept[k] = ok
	}

	require.Equal(t, map[string]bool{key("a"): true, key("b"): false, key("c"): true, key("d"): true}, kept)

	_, ok, err = repo.GetChunk(ctx, other, key("o"), base.Add(time.Hour))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestChunksExpireAndGoWithTheOwner(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner, other := uuid.NewV7(), uuid.NewV7()
	require.NoError(t, repo.PutChunk(ctx, owner, key("a"), speech(1000, 220), base, 1<<20))
	require.NoError(t, repo.PutChunk(ctx, owner, key("b"), speech(1000, 330), base.Add(48*time.Hour), 1<<20))
	require.NoError(t, repo.PutChunk(ctx, other, key("c"), speech(1000, 440), base.Add(48*time.Hour), 1<<20))

	expired, err := repo.ExpireChunks(ctx, base.Add(24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, expired)

	c, err := domain.NewCharacter(uuid.NewV7(), owner, "Лада", "uk-lada", domain.DefaultParams(), base)
	require.NoError(t, err)
	require.NoError(t, repo.InsertCharacter(ctx, c))
	deleted, err := repo.DeleteOwner(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 1, deleted)
	_, ok, err := repo.GetChunk(ctx, owner, key("b"), base.Add(72*time.Hour))
	require.NoError(t, err)
	require.False(t, ok)
	_, ok, err = repo.GetChunk(ctx, other, key("c"), base.Add(72*time.Hour))
	require.NoError(t, err)
	require.True(t, ok)
}
