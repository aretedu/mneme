package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"
	"github.com/aretedu/mneme-poetry/internal/poems/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/poems/domain"
)

var now = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

func TestPoemsRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_POETRY_TEST_DATABASE_URL", "poems", "migrations"))
	ctx := context.Background()
	owner := uuid.NewV7()

	folder, err := domain.NewFolder(uuid.NewV7(), owner, "Кобзар", nil, now)
	require.NoError(t, err)
	require.NoError(t, repo.InsertFolder(ctx, folder))

	p, err := domain.New(uuid.NewV7(), owner, &folder.ID, domain.Input{Title: "Заповіт", Author: "Т. Шевченко", Text: "Як умру, то поховайте\nМене на могилі\n\nСереднього степу"}, now)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(ctx, p))

	got, err := repo.Get(ctx, owner, p.ID)
	require.NoError(t, err)
	require.Equal(t, p.Text, got.Text)
	require.Equal(t, 2, got.Stanzas)
	_, err = repo.Get(ctx, uuid.NewV7(), p.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	list, err := repo.List(ctx, owner)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Empty(t, list[0].Text)
	require.Equal(t, "Як умру, то поховайте", list[0].FirstLine)

	require.NoError(t, p.Edit(domain.Input{Title: "Заповіт", Text: "Як умру"}, now.Add(time.Minute)))
	require.NoError(t, repo.Update(ctx, p, 1))
	require.ErrorIs(t, repo.Update(ctx, p, 1), domain.ErrConflict)
	got, err = repo.Get(ctx, owner, p.ID)
	require.NoError(t, err)
	require.Equal(t, 2, got.Version)

	require.ErrorIs(t, repo.DeleteFolder(ctx, owner, folder.ID), domain.ErrFolderNotEmpty)
	require.NoError(t, repo.Move(ctx, owner, p.ID, nil, now))
	require.NoError(t, repo.DeleteFolder(ctx, owner, folder.ID))
	require.ErrorIs(t, repo.DeleteFolder(ctx, owner, folder.ID), domain.ErrFolderNotFound)

	n, err := repo.Count(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	deleted, err := repo.DeleteUserPoems(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 1, deleted)
}
