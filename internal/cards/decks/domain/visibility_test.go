package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
)

func newPrivate(t *testing.T) domain.Deck {
	t.Helper()
	deck, err := domain.NewDeck(uuid.New(), uuid.New(), "Go", "basics", now)
	require.NoError(t, err)

	return deck
}

func TestParseVisibility(t *testing.T) {
	for _, raw := range []string{"private", "shared", "public"} {
		v, err := domain.ParseVisibility(raw)
		require.NoError(t, err)
		require.Equal(t, domain.Visibility(raw), v)
	}

	_, err := domain.ParseVisibility("PUBLIC")
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestVisibilityTransitions(t *testing.T) {
	later := now.Add(time.Hour)
	deck := newPrivate(t)

	require.NoError(t, deck.SetVisibility(domain.Shared, "first-token-0123456789", later))
	require.Equal(t, domain.Shared, deck.Visibility)
	require.Equal(t, "first-token-0123456789", deck.ShareToken)
	require.Nil(t, deck.PublishedAt)
	require.False(t, deck.Listed())

	require.NoError(t, deck.SetVisibility(domain.Shared, "ignored-because-already-shared", later))
	require.Equal(t, "first-token-0123456789", deck.ShareToken)

	require.NoError(t, deck.SetVisibility(domain.Public, "unused", later))
	require.Empty(t, deck.ShareToken)
	require.Equal(t, later, *deck.PublishedAt)
	require.True(t, deck.Listed())

	require.NoError(t, deck.SetVisibility(domain.Public, "unused", later.Add(time.Hour)))
	require.Equal(t, later, *deck.PublishedAt)

	require.NoError(t, deck.SetVisibility(domain.Private, "", later))
	require.Empty(t, deck.ShareToken)
	require.Nil(t, deck.PublishedAt)

	require.NoError(t, deck.SetVisibility(domain.Shared, "second-token-0123456789", later))
	require.Equal(t, "second-token-0123456789", deck.ShareToken)
}

func TestSharedNeedsToken(t *testing.T) {
	deck := newPrivate(t)

	require.ErrorIs(t, deck.SetVisibility(domain.Shared, "", now), domain.ErrInvalid)
	require.ErrorIs(t, deck.SetVisibility(domain.Visibility("weird"), "x", now), domain.ErrInvalid)
}

func TestRotateShareToken(t *testing.T) {
	deck := newPrivate(t)
	require.ErrorIs(t, deck.RotateShareToken("new-token-0123456789", now), domain.ErrInvalid)

	require.NoError(t, deck.SetVisibility(domain.Shared, "old-token-0123456789", now))
	require.ErrorIs(t, deck.RotateShareToken("old-token-0123456789", now), domain.ErrInvalid)
	require.NoError(t, deck.RotateShareToken("new-token-0123456789", now))
	require.Equal(t, "new-token-0123456789", deck.ShareToken)
}

func TestNewCopyCreditsTheOriginalAuthor(t *testing.T) {
	original := newPrivate(t)
	require.NoError(t, original.SetVisibility(domain.Public, "", now))
	reader := uuid.New()

	first, err := domain.NewCopy(uuid.New(), reader, original, now)
	require.NoError(t, err)
	require.Equal(t, &domain.Origin{DeckID: original.ID, AuthorID: original.UserID}, first.Origin)
	require.Equal(t, domain.Private, first.Visibility)
	require.Equal(t, original.Name, first.Name)
	require.Zero(t, first.Copies)

	second, err := domain.NewCopy(uuid.New(), uuid.New(), first, now)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.Origin.DeckID)
	require.Equal(t, original.UserID, second.Origin.AuthorID)
}
