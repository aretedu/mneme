package usecase_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase"
)

func cardsOf(n int) ([]usecase.Card, []uuid.UUID) {
	cards := make([]usecase.Card, n)
	ids := make([]uuid.UUID, n)

	for i := range cards {
		ids[i] = uuid.NewV7()
		cards[i] = usecase.Card{ID: ids[i], Title: "q"}
	}

	return cards, ids
}

func TestSplitMovesTailPartsIntoNewDecks(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	folder := uuid.New()
	deck := usecase.Deck{ID: uuid.New(), Name: "Words", Description: "d", FolderID: &folder, Locked: true}
	cards, ids := cardsOf(5)
	second, third := usecase.Deck{ID: uuid.New(), Name: "Words (2/3)"}, usecase.Deck{ID: uuid.New(), Name: "Words (3/3)"}

	f.decks.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	f.cards.EXPECT().List(mock.Anything, testUser, deck.ID).Return(cards, nil).Once()
	f.decks.EXPECT().Create(mock.Anything, testUser, "Words (2/3)", "d", &folder).Return(second, nil).Once()
	f.decks.EXPECT().Create(mock.Anything, testUser, "Words (3/3)", "d", &folder).Return(third, nil).Once()
	f.decks.EXPECT().SetAILock(mock.Anything, testUser, second.ID, true).Return(nil).Once()
	f.decks.EXPECT().SetAILock(mock.Anything, testUser, third.ID, true).Return(nil).Once()
	f.review.EXPECT().Copy(mock.Anything, testUser, deck.ID, second.ID).Return(nil).Once()
	f.review.EXPECT().Copy(mock.Anything, testUser, deck.ID, third.ID).Return(nil).Once()
	f.cards.EXPECT().Move(mock.Anything, testUser, deck.ID, second.ID, ids[2:4]).Return(2, nil).Once()
	f.cards.EXPECT().Move(mock.Anything, testUser, deck.ID, third.ID, ids[4:]).Return(1, nil).Once()
	f.decks.EXPECT().Update(mock.Anything, testUser, deck.ID, "Words (1/3)", "d").
		Return(usecase.Deck{ID: deck.ID, Name: "Words (1/3)", Description: "d"}, nil).Once()

	decks, err := f.svc.Split(ctx, testUser, deck.ID, 2)

	require.NoError(t, err)
	require.Len(t, decks, 3)
	require.Equal(t, []string{"Words (1/3)", "Words (2/3)", "Words (3/3)"}, []string{decks[0].Name, decks[1].Name, decks[2].Name})
	require.Equal(t, &folder, decks[0].FolderID)
	require.Equal(t, &folder, decks[2].FolderID)
	require.True(t, decks[1].Locked)
}

func TestSplitRejectsBadSizes(t *testing.T) {
	ctx := context.Background()
	deck := usecase.Deck{ID: uuid.New(), Name: "Words"}

	for _, tc := range []struct {
		cards, size int
		message     string
	}{
		{1, 1, "at least 2 cards"},
		{5, 0, "between 1 and 4"},
		{5, 5, "between 1 and 4"},
		{120, 2, "at most 50 parts"},
	} {
		f := newFixture(t, 1)
		cards, _ := cardsOf(tc.cards)
		f.decks.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
		f.cards.EXPECT().List(mock.Anything, testUser, deck.ID).Return(cards, nil).Once()

		_, err := f.svc.Split(ctx, testUser, deck.ID, tc.size)

		var split *usecase.SplitError
		require.ErrorAs(t, err, &split)
		require.Contains(t, split.Message, tc.message)
	}
}

func TestSplitKeepsLongNamesWithinTheLimit(t *testing.T) {
	f := newFixture(t, 1)
	long := strings.Repeat("я", format.MaxNameRunes)
	deck := usecase.Deck{ID: uuid.New(), Name: long}
	cards, _ := cardsOf(2)
	f.decks.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	f.cards.EXPECT().List(mock.Anything, testUser, deck.ID).Return(cards, nil).Once()
	f.decks.EXPECT().Create(mock.Anything, testUser, mock.MatchedBy(func(name string) bool {
		return len([]rune(name)) == format.MaxNameRunes && strings.HasSuffix(name, " (2/2)")
	}), "", (*uuid.UUID)(nil)).Return(usecase.Deck{ID: uuid.New()}, nil).Once()
	f.review.EXPECT().Copy(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	f.cards.EXPECT().Move(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(1, nil).Once()
	f.decks.EXPECT().Update(mock.Anything, testUser, deck.ID, mock.Anything, "").Return(usecase.Deck{ID: deck.ID}, nil).Once()

	_, err := f.svc.Split(context.Background(), testUser, deck.ID, 1)

	require.NoError(t, err)
}

func TestSplitUnknownDeck(t *testing.T) {
	f := newFixture(t, 1)
	deck := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, deck).Return(usecase.Deck{}, usecase.ErrNotFound).Once()

	_, err := f.svc.Split(context.Background(), testUser, deck, 2)

	require.ErrorIs(t, err, usecase.ErrNotFound)
}
