package usecase_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/cards/usecase/mocks"
)

type imageFixture struct {
	svc    *usecase.Service
	repo   *mocks.MockRepository
	files  *mocks.MockFiles
	images *mocks.MockImageProcessor
	decks  *mocks.MockDecks
}

func newImageFixture(t *testing.T) imageFixture {
	t.Helper()
	repo := mocks.NewMockRepository(t)
	files := mocks.NewMockFiles(t)
	images := mocks.NewMockImageProcessor(t)
	decks := mocks.NewMockDecks(t)
	svc := usecase.NewService(repo, decks, files, images, func() time.Time { return testTime }, testPlugins(t))

	return imageFixture{svc: svc, repo: repo, files: files, images: images, decks: decks}
}

var picture = usecase.Picture{Data: []byte("jpeg-bytes"), ContentType: "image/jpeg", Width: 4, Height: 3}

func image(card domain.Card, owner uuid.UUID) domain.Image {
	return domain.NewImage(uuid.New(), card.ID, owner, uuid.New(), "image/jpeg", 4, 3, 10, testTime)
}

func TestSetImageStoresAndReplaces(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	old := image(card, testUser)
	stored := uuid.New()
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, card.Title, picture).Return(stored, nil).Once()
	f.repo.EXPECT().ReplaceImage(mock.Anything, mock.Anything).Return(&old, nil).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{old.FileID}).Return(nil).Once()

	got, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("raw"))

	require.NoError(t, err)
	require.NotNil(t, got.Image)
	require.Equal(t, stored, got.Image.FileID)
	require.Equal(t, 4, got.Image.Width)
	require.Equal(t, int64(len(picture.Data)), got.Image.Size)
}

func TestSetImageRejectedIsNotStored(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(usecase.Picture{}, &domain.ImageError{Message: "unsupported"}).Once()

	_, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("<svg/>"))

	require.ErrorIs(t, err, domain.ErrImageRejected)
}

func TestSetImageWhenLibraryIsFull(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, card.Title, picture).Return(uuid.UUID{}, domain.ErrStorageFull).Once()

	_, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("raw"))

	require.ErrorIs(t, err, domain.ErrStorageFull)
}

func TestSetImageDatabaseFailureDropsNewFile(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	stored := uuid.New()
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.files.EXPECT().Store(mock.Anything, testUser, card.Title, picture).Return(stored, nil).Once()
	f.repo.EXPECT().ReplaceImage(mock.Anything, mock.Anything).Return(nil, errBoom).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{stored}).Return(nil).Once()

	_, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("raw"))

	require.ErrorIs(t, err, errBoom)
}

func TestSetImageForeignCard(t *testing.T) {
	f := newImageFixture(t)
	id := uuid.New()
	f.repo.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Card{}, domain.ErrNotFound).Once()

	_, err := f.svc.SetImage(context.Background(), testUser, id, strings.NewReader("raw"))

	require.ErrorIs(t, err, domain.ErrNotFound)
	f.images.AssertNotCalled(t, "Normalize", mock.Anything)
}

func TestRemoveAndOpenImage(t *testing.T) {
	ctx := context.Background()
	card := existingCard(t)
	img := image(card, testUser)

	t.Run("remove keeps going when drive fails", func(t *testing.T) {
		f := newImageFixture(t)
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().RemoveImage(mock.Anything, testUser, card.ID).Return(img, nil).Once()
		f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{img.FileID}).Return(errBoom).Once()

		require.NoError(t, f.svc.RemoveImage(ctx, testUser, card.ID))
	})

	t.Run("remove missing", func(t *testing.T) {
		f := newImageFixture(t)
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().RemoveImage(mock.Anything, testUser, card.ID).Return(domain.Image{}, domain.ErrImageNotFound).Once()

		require.ErrorIs(t, f.svc.RemoveImage(ctx, testUser, card.ID), domain.ErrImageNotFound)
	})

	t.Run("open without image", func(t *testing.T) {
		f := newImageFixture(t)
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()

		_, _, err := f.svc.OpenImage(ctx, testUser, card.ID)

		require.ErrorIs(t, err, domain.ErrImageNotFound)
	})

	t.Run("open reads the owner's file", func(t *testing.T) {
		f := newImageFixture(t)
		withImage := card
		withImage.Image = &img
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(withImage, nil).Once()
		f.files.EXPECT().Open(mock.Anything, testUser, img.FileID).Return(io.NopCloser(bytes.NewReader([]byte("x"))), nil).Once()

		body, meta, err := f.svc.OpenImage(ctx, testUser, card.ID)

		require.NoError(t, err)
		require.Equal(t, img, meta)
		require.NoError(t, body.Close())
	})
}

func TestReleaseFiles(t *testing.T) {
	f := newImageFixture(t)
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	f.repo.EXPECT().ReleaseFiles(mock.Anything, testUser, ids).Return(1, nil).Once()

	released, err := f.svc.ReleaseFiles(context.Background(), testUser, ids)

	require.NoError(t, err)
	require.Equal(t, 1, released)
	n, err := f.svc.ReleaseFiles(context.Background(), testUser, nil)
	require.NoError(t, err)
	require.Zero(t, n)
}

func TestDeleteByDeckDropsImageFiles(t *testing.T) {
	f := newImageFixture(t)
	ctx := context.Background()
	files := []uuid.UUID{uuid.New(), uuid.New()}
	f.repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{uuid.New()}, nil).Once()
	f.repo.EXPECT().ImageFilesByDeck(mock.Anything, testUser, testDeck).Return(files, nil).Once()
	f.repo.EXPECT().DeleteByDeck(mock.Anything, testUser, testDeck).Return(nil).Once()
	f.files.EXPECT().Delete(mock.Anything, testUser, files).Return(nil).Once()

	require.NoError(t, f.svc.DeleteByDeck(ctx, testUser, testDeck))
}

func TestCreateMany(t *testing.T) {
	t.Run("stores images and inserts in one go", func(t *testing.T) {
		f := newImageFixture(t)
		stored := uuid.New()
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.files.EXPECT().Store(mock.Anything, testUser, "Q1", picture).Return(stored, nil).Once()

		var inserted []domain.Card
		f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).
			Run(func(_ context.Context, cards []domain.Card) { inserted = cards }).Return(nil).Once()

		n, err := f.svc.CreateMany(t.Context(), testUser, testDeck, []usecase.NewCard{
			{Title: " Q1 ", Content: "A1", Image: &picture},
			{Title: "Q2", Content: "A2"},
		})

		require.NoError(t, err)
		require.Equal(t, 2, n)
		require.Len(t, inserted, 2)
		require.Equal(t, "Q1", inserted[0].Title)
		require.NotNil(t, inserted[0].Image)
		require.Equal(t, stored, inserted[0].Image.FileID)
		require.Equal(t, inserted[0].ID, inserted[0].Image.CardID)
		require.Nil(t, inserted[1].Image)
		require.True(t, inserted[0].CreatedAt.Before(inserted[1].CreatedAt))
	})

	t.Run("invalid card names its position", func(t *testing.T) {
		f := newImageFixture(t)
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()

		_, err := f.svc.CreateMany(t.Context(), testUser, testDeck, []usecase.NewCard{{Title: "ok", Content: "ok"}, {Title: "", Content: "x"}})

		require.ErrorIs(t, err, domain.ErrInvalid)
		require.EqualError(t, err, "card 2: title is required")
	})

	t.Run("insert failure drops stored files", func(t *testing.T) {
		f := newImageFixture(t)
		stored := uuid.New()
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.files.EXPECT().Store(mock.Anything, testUser, "Q", picture).Return(stored, nil).Once()
		f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).Return(errBoom).Once()
		f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{stored}).Return(nil).Once()

		_, err := f.svc.CreateMany(t.Context(), testUser, testDeck, []usecase.NewCard{{Title: "Q", Content: "A", Image: &picture}})

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("full library drops what was stored so far", func(t *testing.T) {
		f := newImageFixture(t)
		stored := uuid.New()
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.files.EXPECT().Store(mock.Anything, testUser, "Q1", picture).Return(stored, nil).Once()
		f.files.EXPECT().Store(mock.Anything, testUser, "Q2", picture).Return(uuid.UUID{}, domain.ErrStorageFull).Once()
		f.files.EXPECT().Delete(mock.Anything, testUser, []uuid.UUID{stored}).Return(nil).Once()

		_, err := f.svc.CreateMany(t.Context(), testUser, testDeck, []usecase.NewCard{{Title: "Q1", Content: "A", Image: &picture}, {Title: "Q2", Content: "A", Image: &picture}})

		require.ErrorIs(t, err, domain.ErrStorageFull)
	})

	t.Run("foreign deck", func(t *testing.T) {
		f := newImageFixture(t)
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(false, nil).Once()

		_, err := f.svc.CreateMany(t.Context(), testUser, testDeck, []usecase.NewCard{{Title: "Q", Content: "A"}})

		require.EqualError(t, err, "deck not found")
	})
}

func TestCopyDeckCopiesCardsAndImages(t *testing.T) {
	f := newImageFixture(t)
	ctx := context.Background()
	author := uuid.New()
	source := existingCard(t)
	source.UserID = author
	img := image(source, author)
	source.Image = &img
	plain := existingCard(t)
	plain.UserID = author
	target := uuid.New()
	copied := uuid.New()
	f.repo.EXPECT().ListDeck(mock.Anything, testDeck).Return([]domain.Card{source, plain}, nil).Once()
	f.files.EXPECT().Copy(mock.Anything, author, img.FileID, testUser, source.Title).Return(copied, nil).Once()

	var inserted []domain.Card
	f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).
		Run(func(_ context.Context, cards []domain.Card) { inserted = cards }).Return(nil).Once()

	n, err := f.svc.CopyDeck(ctx, testDeck, testUser, target)

	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, testUser, inserted[0].UserID)
	require.Equal(t, target, inserted[0].DeckID)
	require.NotEqual(t, source.ID, inserted[0].ID)
	require.Equal(t, copied, inserted[0].Image.FileID)
	require.Equal(t, testUser, inserted[0].Image.UserID)
	require.Nil(t, inserted[1].Image)
}

func TestCopyDeckFailureDropsCopiedFiles(t *testing.T) {
	f := newImageFixture(t)
	source := existingCard(t)
	img := image(source, source.UserID)
	source.Image = &img
	copied := uuid.New()
	target := uuid.New()
	f.repo.EXPECT().ListDeck(mock.Anything, testDeck).Return([]domain.Card{source}, nil).Once()
	f.files.EXPECT().Copy(mock.Anything, source.UserID, img.FileID, target, source.Title).Return(copied, nil).Once()
	f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).Return(errBoom).Once()
	f.files.EXPECT().Delete(mock.Anything, target, []uuid.UUID{copied}).Return(nil).Once()

	_, err := f.svc.CopyDeck(context.Background(), testDeck, target, uuid.New())

	require.ErrorIs(t, err, errBoom)
}
