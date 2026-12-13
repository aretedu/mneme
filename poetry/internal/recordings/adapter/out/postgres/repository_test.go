package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"
	"github.com/aretedu/mneme-poetry/internal/recordings/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
)

func TestRecordingsRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_POETRY_TEST_DATABASE_URL", "recordings", "migrations"))
	ctx := context.Background()
	owner, poem := uuid.NewV7(), uuid.NewV7()
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	key := "k1"

	recs := []domain.Recording{
		{ID: uuid.NewV7(), UserID: owner, PoemID: poem, StanzaKey: &key, FileID: uuid.NewV7(), ContentType: "audio/webm", Size: 10, DurationMs: 1000, CreatedAt: now},
		{ID: uuid.NewV7(), UserID: owner, PoemID: poem, FileID: uuid.NewV7(), ContentType: "audio/ogg", Size: 20, DurationMs: 2000, CreatedAt: now.Add(time.Second)},
		{ID: uuid.NewV7(), UserID: owner, PoemID: poem, FileID: uuid.NewV7(), ContentType: "audio/ogg", Size: 30, DurationMs: 0, CreatedAt: now.Add(2 * time.Second)},
	}
	for _, r := range recs {
		require.NoError(t, repo.Insert(ctx, r))
	}

	list, err := repo.List(ctx, owner, poem)
	require.NoError(t, err)
	require.Len(t, list, 3)
	require.Equal(t, recs[2].ID, list[0].ID)
	got, err := repo.Get(ctx, owner, recs[0].ID)
	require.NoError(t, err)
	require.Equal(t, "k1", *got.StanzaKey)

	n, err := repo.DeleteByFiles(ctx, owner, []uuid.UUID{recs[1].FileID})
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.NoError(t, repo.Delete(ctx, owner, recs[2].ID))
	files, err := repo.DeletePoem(ctx, owner, poem)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{recs[0].FileID}, files)
}
