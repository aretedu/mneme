package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"
	"github.com/aretedu/mneme-poetry/internal/associations/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

func TestAssociationsRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_POETRY_TEST_DATABASE_URL", "associations", "migrations"))
	ctx := context.Background()
	owner, poem := uuid.NewV7(), uuid.NewV7()
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	lines := verse.Parse("раз\nдва").Lines
	d := domain.Drawing{Width: 100, Height: 100, Strokes: []domain.Stroke{{Color: "#ff0000", Width: 2, Erase: true, Points: []int{1, 2, 3, 4}}}}
	a, err := domain.New(uuid.NewV7(), owner, poem, lines, 0, 1, d, now)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(ctx, a))

	got, err := repo.Get(ctx, owner, a.ID)
	require.NoError(t, err)
	require.Equal(t, a.Drawing, got.Drawing)
	require.Equal(t, "раз\nдва", got.Anchor)

	got.Detached = true
	require.NoError(t, repo.Update(ctx, got))
	list, err := repo.List(ctx, owner, poem)
	require.NoError(t, err)
	require.True(t, list[0].Detached)

	n, err := repo.Count(ctx, owner, poem)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.ErrorIs(t, repo.Delete(ctx, uuid.NewV7(), a.ID), domain.ErrNotFound)
	deleted, err := repo.DeletePoem(ctx, owner, poem)
	require.NoError(t, err)
	require.Equal(t, 1, deleted)
}
