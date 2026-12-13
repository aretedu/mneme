package usecase_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

func TestSetVisibilityShared(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)

	var saved domain.Deck
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).Run(func(_ context.Context, d domain.Deck) { saved = d }).Return(nil).Once()

	got, err := svc.SetVisibility(ctx, testUser, deck.ID, domain.Shared)

	require.NoError(t, err)
	require.Equal(t, saved, got)
	require.Equal(t, domain.Shared, got.Visibility)
	require.Equal(t, "token-part-01token-part-02", got.ShareToken)
}

func TestSetVisibilityUnknownDeck(t *testing.T) {
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Deck{}, domain.ErrNotFound).Once()

	_, err := svc.SetVisibility(context.Background(), testUser, id, domain.Public)

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRotateShareLink(t *testing.T) {
	ctx := context.Background()

	t.Run("shared deck gets a new token", func(t *testing.T) {
		svc, repo := newService(t)
		deck := existingDeck(t)
		require.NoError(t, deck.SetVisibility(domain.Shared, "old-token-0123456789", testTime))
		repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil).Once()

		got, err := svc.RotateShareLink(ctx, testUser, deck.ID)

		require.NoError(t, err)
		require.Equal(t, "token-part-01token-part-02", got.ShareToken)
	})

	t.Run("private deck has no link", func(t *testing.T) {
		svc, repo := newService(t)
		deck := existingDeck(t)
		repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()

		_, err := svc.RotateShareLink(ctx, testUser, deck.ID)

		require.ErrorIs(t, err, domain.ErrInvalid)
	})
}

func TestSharedRejectsImplausibleTokens(t *testing.T) {
	svc, _ := newService(t)

	for _, token := range []string{"", "short", strings.Repeat("x", 129)} {
		_, err := svc.Shared(context.Background(), token)

		require.ErrorIs(t, err, domain.ErrNotFound)
	}
}

func TestSharedAndPublicLookups(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)
	token := "valid-token-0123456789"
	repo.EXPECT().GetShared(mock.Anything, token).Return(deck, nil).Once()
	repo.EXPECT().GetPublic(mock.Anything, deck.ID).Return(domain.Deck{}, domain.ErrNotFound).Once()
	repo.EXPECT().ListPublic(mock.Anything, "go", 20, 40).Return([]domain.Deck{deck}, nil).Once()

	got, err := svc.Shared(ctx, token)
	require.NoError(t, err)
	require.Equal(t, deck, got)

	_, err = svc.Public(ctx, deck.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	list, err := svc.ListPublic(ctx, "  go ", 20, 40)
	require.NoError(t, err)
	require.Len(t, list, 1)
}

func TestCreateCopyAndCountCopy(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	source := existingDeck(t)
	reader := uuid.New()

	var inserted domain.Deck
	repo.EXPECT().Insert(mock.Anything, mock.Anything).Run(func(_ context.Context, d domain.Deck) { inserted = d }).Return(nil).Once()
	repo.EXPECT().IncrementCopies(mock.Anything, source.ID).Return(nil).Once()

	copied, err := svc.CreateCopy(ctx, reader, source)
	require.NoError(t, err)
	require.NoError(t, svc.CountCopy(ctx, source.ID))

	require.Equal(t, inserted, copied)
	require.Equal(t, reader, copied.UserID)
	require.Equal(t, &domain.Origin{DeckID: source.ID, AuthorID: source.UserID}, copied.Origin)
	require.Equal(t, domain.Private, copied.Visibility)
}
