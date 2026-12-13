package usecase_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/registry/usecase"
	"github.com/aretedu/mneme/internal/cards/registry/usecase/mocks"
)

var (
	errBoom   = errors.New("boom")
	published = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
)

type fixture struct {
	svc     *usecase.Service
	decks   *mocks.MockDecks
	cards   *mocks.MockCards
	authors *mocks.MockAuthors
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	decks := mocks.NewMockDecks(t)
	cards := mocks.NewMockCards(t)
	authors := mocks.NewMockAuthors(t)

	return fixture{svc: usecase.NewService(decks, cards, authors), decks: decks, cards: cards, authors: authors}
}

func publicDeck(owner uuid.UUID) usecase.Deck {
	return usecase.Deck{ID: uuid.New(), OwnerID: owner, Name: "Go", PublishedAt: &published}
}

func TestBrowseJoinsCountsAndAuthors(t *testing.T) {
	f := newFixture(t)
	ada, grace := uuid.New(), uuid.New()
	first := publicDeck(ada)
	second := publicDeck(grace)
	second.Origin = &usecase.Origin{DeckID: first.ID, AuthorID: ada}
	f.decks.EXPECT().ListPublic(mock.Anything, "go", 20, 0).Return([]usecase.Deck{first, second}, nil).Once()
	f.cards.EXPECT().Count(mock.Anything, []uuid.UUID{first.ID, second.ID}).Return(map[uuid.UUID]int{first.ID: 3}, nil).Once()
	f.authors.EXPECT().Lookup(mock.Anything, mock.MatchedBy(func(ids []uuid.UUID) bool { return len(ids) == 2 })).
		Return(map[uuid.UUID]usecase.Author{ada: {ID: ada, DisplayName: "Ada"}, grace: {ID: grace, DisplayName: "Grace"}}, nil).Once()

	got, err := f.svc.Browse(context.Background(), "  go ", 20, 0)

	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, 3, got[0].Cards)
	require.Equal(t, "Ada", got[0].Author.DisplayName)
	require.Equal(t, usecase.AccessPublic, got[0].Access)
	require.Zero(t, got[1].Cards)
	require.Equal(t, "Grace", got[1].Author.DisplayName)
	require.Equal(t, "Ada", got[1].OriginAuthor.DisplayName)
}

func TestBrowseSurvivesMissingAuthors(t *testing.T) {
	f := newFixture(t)
	deck := publicDeck(uuid.New())
	f.decks.EXPECT().ListPublic(mock.Anything, "", 10, 0).Return([]usecase.Deck{deck}, nil).Once()
	f.cards.EXPECT().Count(mock.Anything, mock.Anything).Return(map[uuid.UUID]int{}, nil).Once()
	f.authors.EXPECT().Lookup(mock.Anything, mock.Anything).Return(nil, errBoom).Once()

	got, err := f.svc.Browse(context.Background(), "", 10, 0)

	require.NoError(t, err)
	require.Nil(t, got[0].Author)
}

func TestBrowseValidatesPaging(t *testing.T) {
	f := newFixture(t)
	for _, tt := range []struct {
		query         string
		limit, offset int
	}{
		{"", 0, 0},
		{"", usecase.MaxPageSize + 1, 0},
		{"", 10, -1},
		{"", 10, usecase.MaxOffset + 1},
		{strings.Repeat("я", usecase.MaxQueryLength+1), 10, 0},
	} {
		_, err := f.svc.Browse(context.Background(), tt.query, tt.limit, tt.offset)

		var validation *usecase.ValidationError
		require.ErrorAs(t, err, &validation)
	}
}

func TestPublicDetailTruncatesLongDecks(t *testing.T) {
	f := newFixture(t)
	owner := uuid.New()
	deck := publicDeck(owner)
	cards := make([]usecase.Card, usecase.PreviewCards+5)
	f.decks.EXPECT().Public(mock.Anything, deck.ID).Return(deck, nil).Once()
	f.cards.EXPECT().List(mock.Anything, deck.ID).Return(cards, nil).Once()
	f.authors.EXPECT().Lookup(mock.Anything, []uuid.UUID{owner}).Return(map[uuid.UUID]usecase.Author{}, nil).Once()

	detail, err := f.svc.Public(context.Background(), deck.ID)

	require.NoError(t, err)
	require.Len(t, detail.Cards, usecase.PreviewCards)
	require.True(t, detail.Truncated)
	require.Equal(t, usecase.PreviewCards+5, detail.Summary.Cards)
}

func TestSharedDetail(t *testing.T) {
	f := newFixture(t)
	deck := publicDeck(uuid.New())
	f.decks.EXPECT().Shared(mock.Anything, "token").Return(deck, nil).Once()
	f.cards.EXPECT().List(mock.Anything, deck.ID).Return(nil, nil).Once()
	f.authors.EXPECT().Lookup(mock.Anything, mock.Anything).Return(nil, nil).Once()

	detail, err := f.svc.Shared(context.Background(), "token")

	require.NoError(t, err)
	require.Equal(t, usecase.AccessShared, detail.Summary.Access)
}

func TestUnknownDeck(t *testing.T) {
	f := newFixture(t)
	id := uuid.New()
	f.decks.EXPECT().Public(mock.Anything, id).Return(usecase.Deck{}, usecase.ErrNotFound).Times(3)

	_, err := f.svc.Public(context.Background(), id)
	require.ErrorIs(t, err, usecase.ErrNotFound)
	_, err = f.svc.CopyPublic(context.Background(), uuid.New(), id)
	require.ErrorIs(t, err, usecase.ErrNotFound)
	_, _, err = f.svc.PublicImage(context.Background(), id, uuid.New())
	require.ErrorIs(t, err, usecase.ErrNotFound)
}

func TestCopy(t *testing.T) {
	f := newFixture(t)
	reader := uuid.New()
	source := publicDeck(uuid.New())
	copyID := uuid.New()
	f.decks.EXPECT().Public(mock.Anything, source.ID).Return(source, nil).Once()
	f.decks.EXPECT().CreateCopy(mock.Anything, reader, source).Return(copyID, nil).Once()
	f.cards.EXPECT().Copy(mock.Anything, source.ID, reader, copyID).Return(7, nil).Once()
	f.decks.EXPECT().CountCopy(mock.Anything, source.ID).Return(errBoom).Once()

	got, err := f.svc.CopyPublic(context.Background(), reader, source.ID)

	require.NoError(t, err)
	require.Equal(t, usecase.Copied{DeckID: copyID, Cards: 7}, got)
}

func TestCopyRollsBackTheDeckWhenCardsFail(t *testing.T) {
	f := newFixture(t)
	reader := uuid.New()
	source := publicDeck(uuid.New())
	copyID := uuid.New()
	f.decks.EXPECT().Shared(mock.Anything, "token").Return(source, nil).Once()
	f.decks.EXPECT().CreateCopy(mock.Anything, reader, source).Return(copyID, nil).Once()
	f.cards.EXPECT().Copy(mock.Anything, source.ID, reader, copyID).Return(0, errBoom).Once()
	f.decks.EXPECT().Delete(mock.Anything, reader, copyID).Return(nil).Once()

	_, err := f.svc.CopyShared(context.Background(), reader, "token")

	require.ErrorIs(t, err, errBoom)
	f.decks.AssertNotCalled(t, "CountCopy", mock.Anything, mock.Anything)
}

func TestImages(t *testing.T) {
	f := newFixture(t)
	deck := publicDeck(uuid.New())
	card := uuid.New()
	f.decks.EXPECT().Shared(mock.Anything, "token").Return(deck, nil).Once()
	f.cards.EXPECT().OpenImage(mock.Anything, deck.ID, card).Return(io.NopCloser(strings.NewReader("x")), usecase.ImageInfo{ContentType: "image/png", Size: 1}, nil).Once()

	body, info, err := f.svc.SharedImage(context.Background(), "token", card)

	require.NoError(t, err)
	require.Equal(t, "image/png", info.ContentType)
	require.NoError(t, body.Close())
}

func TestAuthorsKeepsRequestOrder(t *testing.T) {
	f := newFixture(t)
	a, b := uuid.New(), uuid.New()
	f.authors.EXPECT().Lookup(mock.Anything, []uuid.UUID{a, b}).Return(map[uuid.UUID]usecase.Author{b: {ID: b, DisplayName: "B"}, a: {ID: a, DisplayName: "A"}}, nil).Once()

	got, err := f.svc.Authors(context.Background(), []uuid.UUID{a, b})

	require.NoError(t, err)
	require.Equal(t, []string{"A", "B"}, []string{got[0].DisplayName, got[1].DisplayName})

	_, err = f.svc.Authors(context.Background(), make([]uuid.UUID, usecase.MaxAuthorIDs+1))

	var validation *usecase.ValidationError
	require.ErrorAs(t, err, &validation)
}
