package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
)

func TestFolders(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	owner := uuid.NewV7()
	now := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
	root, err := domain.NewFolder(uuid.NewV7(), owner, "Мови", nil, now)
	require.NoError(t, err)
	child, err := domain.NewFolder(uuid.NewV7(), owner, "Англійська", &root.ID, now)
	require.NoError(t, err)
	require.NoError(t, repo.InsertFolder(ctx, root))
	require.NoError(t, repo.InsertFolder(ctx, child))
	deck, err := domain.NewDeck(uuid.NewV7(), owner, "Words", "", now)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(ctx, deck))

	require.NoError(t, repo.MoveDeck(ctx, owner, deck.ID, &child.ID, now))
	got, err := repo.Get(ctx, owner, deck.ID)
	require.NoError(t, err)
	require.Equal(t, &child.ID, got.FolderID)

	require.ErrorIs(t, repo.DeleteFolder(ctx, owner, root.ID), domain.ErrFolderNotEmpty)
	require.ErrorIs(t, repo.DeleteFolder(ctx, owner, child.ID), domain.ErrFolderNotEmpty)
	require.ErrorIs(t, repo.DeleteFolder(ctx, uuid.NewV7(), child.ID), domain.ErrFolderNotFound)

	require.NoError(t, repo.MoveDeck(ctx, owner, deck.ID, nil, now))
	require.NoError(t, repo.DeleteFolder(ctx, owner, child.ID))

	list, err := repo.ListFolders(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, []domain.Folder{root}, list)

	nested, err := domain.NewFolder(uuid.NewV7(), owner, "Б", &root.ID, now)
	require.NoError(t, err)
	require.NoError(t, repo.InsertFolder(ctx, nested))
	n, err := repo.DeleteUserFolders(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 2, n)
}
