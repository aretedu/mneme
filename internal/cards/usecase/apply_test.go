package usecase_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
)

func deckCard(t *testing.T, title string) domain.Card {
	t.Helper()
	card, err := domain.NewCard(uuid.New(), testUser, testDeck, title, "answer", testTime)
	require.NoError(t, err)
	return card
}

func TestApplyDeck(t *testing.T) {
	f := newImageFixture(t)
	keep, edit, gone := deckCard(t, "keep"), deckCard(t, "edit"), deckCard(t, "gone")
	img := image(keep, testUser)
	keep.Image = &img
	var hooked []uuid.UUID
	f.svc.OnDelete(func(_ context.Context, _ uuid.UUID, ids []uuid.UUID) error {
		hooked = ids
		return nil
	})
	f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
	f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return([]domain.Card{keep, edit, gone}, nil).Once()
	f.repo.EXPECT().ApplyDeck(mock.Anything, testUser, mock.Anything, mock.Anything, []uuid.UUID{gone.ID}, []uuid.UUID{keep.ID}).
		RunAndReturn(func(_ context.Context, _ uuid.UUID, inserts, updates []domain.Card, _, _ []uuid.UUID) ([]uuid.UUID, error) {
			require.Len(t, inserts, 2)
			require.Equal(t, "new 1", inserts[0].Title)
			require.True(t, inserts[0].CreatedAt.Before(inserts[1].CreatedAt))
			require.Len(t, updates, 1)
			require.Equal(t, edit.ID, updates[0].ID)
			require.Equal(t, "edited", updates[0].Title)
			require.Equal(t, edit.CreatedAt, updates[0].CreatedAt)
			return []uuid.UUID{img.FileID}, nil
		}).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{img.FileID}).Return(nil).Once()

	err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, usecase.DeckChanges{
		Create:     []usecase.NewCard{{Title: "new 1", Content: "a"}, {Title: "new 2", Content: "b"}},
		Update:     []usecase.CardEdit{{ID: edit.ID, Title: " edited ", Content: "answer"}},
		Delete:     []uuid.UUID{gone.ID},
		DropImages: []uuid.UUID{keep.ID},
	})

	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{gone.ID}, hooked)
}

func TestApplyDeckRejectsCardsFromOtherDecks(t *testing.T) {
	stranger := uuid.New()
	for name, changes := range map[string]usecase.DeckChanges{
		"update": {Update: []usecase.CardEdit{{ID: stranger, Title: "t", Content: "c"}}},
		"delete": {Delete: []uuid.UUID{stranger}},
		"image":  {DropImages: []uuid.UUID{stranger}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newImageFixture(t)
			f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
			f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return([]domain.Card{deckCard(t, "mine")}, nil).Once()

			err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, changes)

			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestApplyDeckValidatesBeforeWriting(t *testing.T) {
	f := newImageFixture(t)
	f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
	f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return(nil, nil).Once()

	err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, usecase.DeckChanges{Create: []usecase.NewCard{{Title: "", Content: "x"}}})

	require.ErrorIs(t, err, domain.ErrInvalid)
}
