package cards

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
)

type fakeDecks struct {
	deleted uuid.UUID
	err     error
}

func (f *fakeDecks) DeleteAllForUser(_ context.Context, userID uuid.UUID) (int, error) {
	f.deleted = userID
	return 2, f.err
}

type fakeCards struct {
	err error
}

func (f fakeCards) Count(context.Context, uuid.UUID) (int, error) {
	return 7, f.err
}

func TestDeleteUserData(t *testing.T) {
	decks := &fakeDecks{}
	id := uuid.New()

	deleted, err := userData{decks: decks, cards: fakeCards{}}.Delete(context.Background(), id)

	require.NoError(t, err)
	require.Equal(t, id, decks.deleted)
	require.Equal(t, Deleted{Decks: 2, Cards: 7}, deleted)
}

func TestDeleteUserDataFailures(t *testing.T) {
	boom := errors.New("boom")
	id := uuid.New()

	_, err := userData{decks: &fakeDecks{}, cards: fakeCards{err: boom}}.Delete(context.Background(), id)
	require.ErrorIs(t, err, boom)

	_, err = userData{decks: &fakeDecks{err: boom}, cards: fakeCards{}}.Delete(context.Background(), id)
	require.ErrorIs(t, err, boom)
}
