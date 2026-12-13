package app

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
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

	resp, err := userData{decks: decks, cards: fakeCards{}}.DeleteUserData(context.Background(), &cardsv1.DeleteUserDataRequest{UserId: id.String()})

	require.NoError(t, err)
	require.Equal(t, id, decks.deleted)
	require.EqualValues(t, 2, resp.GetDecks())
	require.EqualValues(t, 7, resp.GetCards())
}

func TestDeleteUserDataRejectsBadIDs(t *testing.T) {
	for _, raw := range []string{"", "nope", uuid.Nil().String()} {
		_, err := userData{decks: &fakeDecks{}, cards: fakeCards{}}.DeleteUserData(context.Background(), &cardsv1.DeleteUserDataRequest{UserId: raw})

		require.Equal(t, codes.InvalidArgument, status.Code(err), raw)
	}
}

func TestDeleteUserDataFailures(t *testing.T) {
	boom := errors.New("boom")
	id := uuid.New().String()

	_, err := userData{decks: &fakeDecks{}, cards: fakeCards{err: boom}}.DeleteUserData(context.Background(), &cardsv1.DeleteUserDataRequest{UserId: id})
	require.ErrorIs(t, err, boom)

	_, err = userData{decks: &fakeDecks{err: boom}, cards: fakeCards{}}.DeleteUserData(context.Background(), &cardsv1.DeleteUserDataRequest{UserId: id})
	require.ErrorIs(t, err, boom)
}
