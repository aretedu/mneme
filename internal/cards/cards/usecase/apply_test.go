package usecase_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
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
	f.repo.EXPECT().ApplyDeck(mock.Anything, testUser, mock.Anything).
		RunAndReturn(func(_ context.Context, _ uuid.UUID, change usecase.DeckChange) ([]uuid.UUID, error) {
			inserts, updates := change.Inserts, change.Updates
			require.Equal(t, []uuid.UUID{gone.ID}, change.Deletes)
			require.Equal(t, []uuid.UUID{keep.ID}, change.DropImages)
			require.Empty(t, change.Images)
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

func TestApplyDeckStoresPhotos(t *testing.T) {
	f := newImageFixture(t)
	withPhoto, plain := deckCard(t, "with photo"), deckCard(t, "plain")
	old := image(withPhoto, testUser)
	withPhoto.Image = &old
	newFile, replaced, attached := uuid.New(), uuid.New(), uuid.New()
	f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
	f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return([]domain.Card{withPhoto, plain}, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, "new", picture).Return(newFile, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, "with photo", picture).Return(replaced, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, "plain", picture).Return(attached, nil).Once()
	f.repo.EXPECT().ApplyDeck(mock.Anything, testUser, mock.Anything).
		RunAndReturn(func(_ context.Context, _ uuid.UUID, change usecase.DeckChange) ([]uuid.UUID, error) {
			require.Equal(t, []uuid.UUID{withPhoto.ID}, change.DropImages)
			require.Len(t, change.Images, 3)
			require.Equal(t, change.Inserts[0].ID, change.Images[0].CardID)
			require.Equal(t, newFile, change.Images[0].FileID)
			require.Equal(t, withPhoto.ID, change.Images[1].CardID)
			require.Equal(t, plain.ID, change.Images[2].CardID)

			return []uuid.UUID{old.FileID}, nil
		}).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{old.FileID}).Return(nil).Once()

	err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, usecase.DeckChanges{
		Create: []usecase.NewCard{{Title: "new", Content: "a", Image: &picture}},
		Images: []usecase.CardPicture{{CardID: withPhoto.ID, Picture: picture}, {CardID: plain.ID, Picture: picture}},
	})

	require.NoError(t, err)
}

func TestApplyDeckDropsStoredPhotosWhenWritingFails(t *testing.T) {
	f := newImageFixture(t)
	card := deckCard(t, "card")
	stored := uuid.New()
	f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
	f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return([]domain.Card{card}, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, "card", picture).Return(stored, nil).Once()
	f.repo.EXPECT().ApplyDeck(mock.Anything, testUser, mock.Anything).Return(nil, domain.ErrNotFound).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{stored}).Return(nil).Once()

	err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, usecase.DeckChanges{Images: []usecase.CardPicture{{CardID: card.ID, Picture: picture}}})

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestApplyDeckRejectsPhotoOnDeletedCard(t *testing.T) {
	f := newImageFixture(t)
	card := deckCard(t, "card")
	f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
	f.repo.EXPECT().List(mock.Anything, testUser, mock.Anything).Return([]domain.Card{card}, nil).Once()

	err := f.svc.ApplyDeck(context.Background(), testUser, testDeck, usecase.DeckChanges{Delete: []uuid.UUID{card.ID}, Images: []usecase.CardPicture{{CardID: card.ID, Picture: picture}}})

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestApplyDeckRejectsCardsFromOtherDecks(t *testing.T) {
	stranger := uuid.New()
	for name, changes := range map[string]usecase.DeckChanges{
		"update": {Update: []usecase.CardEdit{{ID: stranger, Title: "t", Content: "c"}}},
		"delete": {Delete: []uuid.UUID{stranger}},
		"image":  {DropImages: []uuid.UUID{stranger}},
		"photo":  {Images: []usecase.CardPicture{{CardID: stranger, Picture: picture}}},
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
