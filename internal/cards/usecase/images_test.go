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
	blobs  *mocks.MockBlobs
	images *mocks.MockImageProcessor
	decks  *mocks.MockDecks
}

func newImageFixture(t *testing.T) imageFixture {
	t.Helper()
	repo := mocks.NewMockRepository(t)
	blobs := mocks.NewMockBlobs(t)
	images := mocks.NewMockImageProcessor(t)
	decks := mocks.NewMockDecks(t)
	svc := usecase.NewService(repo, decks, blobs, images, func() time.Time { return testTime })
	return imageFixture{svc: svc, repo: repo, blobs: blobs, images: images, decks: decks}
}

var picture = usecase.Picture{Data: []byte("jpeg-bytes"), ContentType: "image/jpeg", Width: 4, Height: 3}

func TestSetImageStoresAndReplaces(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	old := domain.NewImage(uuid.New(), card.ID, testUser, "image/png", 1, 1, 10, testTime)
	var putKey string
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.blobs.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, int64(len(picture.Data)), "image/jpeg").
		Run(func(_ context.Context, key string, r io.Reader, _ int64, _ string) {
			putKey = key
			body, _ := io.ReadAll(r)
			require.Equal(t, picture.Data, body)
		}).Return(nil).Once()
	f.repo.EXPECT().ReplaceImage(mock.Anything, mock.Anything).Return(&old, nil).Once()
	f.blobs.EXPECT().Delete(mock.Anything, old.ObjectKey).Return(nil).Once()

	got, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("raw"))

	require.NoError(t, err)
	require.NotNil(t, got.Image)
	require.Equal(t, putKey, got.Image.ObjectKey)
	require.True(t, strings.HasPrefix(putKey, "cards/"+testUser.String()+"/"))
	require.Equal(t, 4, got.Image.Width)
}

func TestSetImageRejectedIsNotStored(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(usecase.Picture{}, &domain.ImageError{Message: "unsupported"}).Once()

	_, err := f.svc.SetImage(context.Background(), testUser, card.ID, strings.NewReader("<svg/>"))

	require.ErrorIs(t, err, domain.ErrImageRejected)
	f.blobs.AssertNotCalled(t, "Put", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetImageDatabaseFailureDropsNewObject(t *testing.T) {
	f := newImageFixture(t)
	card := existingCard(t)
	var putKey string
	f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.blobs.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, key string, _ io.Reader, _ int64, _ string) { putKey = key }).Return(nil).Once()
	f.repo.EXPECT().ReplaceImage(mock.Anything, mock.Anything).Return(nil, errBoom).Once()
	f.blobs.EXPECT().Delete(mock.Anything, mock.MatchedBy(func(key string) bool { return key == putKey })).Return(nil).Once()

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
	image := domain.NewImage(uuid.New(), card.ID, testUser, "image/jpeg", 4, 3, 10, testTime)

	t.Run("remove", func(t *testing.T) {
		f := newImageFixture(t)
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
		f.repo.EXPECT().RemoveImage(mock.Anything, testUser, card.ID).Return(image, nil).Once()
		f.blobs.EXPECT().Delete(mock.Anything, image.ObjectKey).Return(errBoom).Once()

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

	t.Run("open", func(t *testing.T) {
		f := newImageFixture(t)
		withImage := card
		withImage.Image = &image
		f.repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(withImage, nil).Once()
		f.blobs.EXPECT().Get(mock.Anything, image.ObjectKey).Return(io.NopCloser(bytes.NewReader([]byte("x"))), nil).Once()

		body, meta, err := f.svc.OpenImage(ctx, testUser, card.ID)

		require.NoError(t, err)
		require.Equal(t, image, meta)
		require.NoError(t, body.Close())
	})
}

func TestDeleteByDeckDropsImageObjects(t *testing.T) {
	f := newImageFixture(t)
	ctx := context.Background()
	f.repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{uuid.New()}, nil).Once()
	f.repo.EXPECT().ImageKeysByDeck(mock.Anything, testUser, testDeck).Return([]string{"k1", "k2"}, nil).Once()
	f.repo.EXPECT().DeleteByDeck(mock.Anything, testUser, testDeck).Return(nil).Once()
	f.blobs.EXPECT().Delete(mock.Anything, "k1").Return(nil).Once()
	f.blobs.EXPECT().Delete(mock.Anything, "k2").Return(nil).Once()

	require.NoError(t, f.svc.DeleteByDeck(ctx, testUser, testDeck))
}

func TestCreateMany(t *testing.T) {
	ctx := context.Background()

	t.Run("stores images and inserts in one go", func(t *testing.T) {
		f := newImageFixture(t)
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.blobs.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "image/jpeg").Return(nil).Once()
		var inserted []domain.Card
		f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).
			Run(func(_ context.Context, cards []domain.Card) { inserted = cards }).Return(nil).Once()

		n, err := f.svc.CreateMany(ctx, testUser, testDeck, []usecase.NewCard{
			{Title: " Q1 ", Content: "A1", Image: &picture},
			{Title: "Q2", Content: "A2"},
		})

		require.NoError(t, err)
		require.Equal(t, 2, n)
		require.Len(t, inserted, 2)
		require.Equal(t, "Q1", inserted[0].Title)
		require.NotNil(t, inserted[0].Image)
		require.Equal(t, inserted[0].ID, inserted[0].Image.CardID)
		require.Nil(t, inserted[1].Image)
		require.True(t, inserted[0].CreatedAt.Before(inserted[1].CreatedAt))
	})

	t.Run("invalid card names its position", func(t *testing.T) {
		f := newImageFixture(t)
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()

		_, err := f.svc.CreateMany(ctx, testUser, testDeck, []usecase.NewCard{{Title: "ok", Content: "ok"}, {Title: "", Content: "x"}})

		require.ErrorIs(t, err, domain.ErrInvalid)
		require.EqualError(t, err, "card 2: title is required")
	})

	t.Run("insert failure drops stored objects", func(t *testing.T) {
		f := newImageFixture(t)
		var putKey string
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Once()
		f.blobs.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Run(func(_ context.Context, key string, _ io.Reader, _ int64, _ string) { putKey = key }).Return(nil).Once()
		f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).Return(errBoom).Once()
		f.blobs.EXPECT().Delete(mock.Anything, mock.MatchedBy(func(key string) bool { return key == putKey })).Return(nil).Once()

		_, err := f.svc.CreateMany(ctx, testUser, testDeck, []usecase.NewCard{{Title: "Q", Content: "A", Image: &picture}})

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("foreign deck", func(t *testing.T) {
		f := newImageFixture(t)
		f.decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(false, nil).Once()

		_, err := f.svc.CreateMany(ctx, testUser, testDeck, []usecase.NewCard{{Title: "Q", Content: "A"}})

		require.EqualError(t, err, "deck not found")
	})
}

func TestCopyDeckCopiesCardsAndImages(t *testing.T) {
	f := newImageFixture(t)
	ctx := context.Background()
	author := uuid.New()
	source := existingCard(t)
	source.UserID = author
	image := domain.NewImage(uuid.New(), source.ID, author, "image/jpeg", 4, 3, 10, testTime)
	source.Image = &image
	plain := existingCard(t)
	plain.UserID = author
	target := uuid.New()
	f.repo.EXPECT().ListDeck(mock.Anything, testDeck).Return([]domain.Card{source, plain}, nil).Once()
	var copiedKey string
	f.blobs.EXPECT().Copy(mock.Anything, image.ObjectKey, mock.Anything).
		Run(func(_ context.Context, _ string, dst string) { copiedKey = dst }).Return(nil).Once()
	var inserted []domain.Card
	f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).
		Run(func(_ context.Context, cards []domain.Card) { inserted = cards }).Return(nil).Once()

	n, err := f.svc.CopyDeck(ctx, testDeck, testUser, target)

	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, testUser, inserted[0].UserID)
	require.Equal(t, target, inserted[0].DeckID)
	require.NotEqual(t, source.ID, inserted[0].ID)
	require.Equal(t, copiedKey, inserted[0].Image.ObjectKey)
	require.True(t, strings.HasPrefix(copiedKey, "cards/"+testUser.String()+"/"))
	require.Nil(t, inserted[1].Image)
}

func TestCopyDeckFailureDropsCopiedObjects(t *testing.T) {
	f := newImageFixture(t)
	source := existingCard(t)
	image := domain.NewImage(uuid.New(), source.ID, source.UserID, "image/jpeg", 4, 3, 10, testTime)
	source.Image = &image
	f.repo.EXPECT().ListDeck(mock.Anything, testDeck).Return([]domain.Card{source}, nil).Once()
	var copiedKey string
	f.blobs.EXPECT().Copy(mock.Anything, image.ObjectKey, mock.Anything).
		Run(func(_ context.Context, _ string, dst string) { copiedKey = dst }).Return(nil).Once()
	f.repo.EXPECT().InsertMany(mock.Anything, mock.Anything).Return(errBoom).Once()
	f.blobs.EXPECT().Delete(mock.Anything, mock.MatchedBy(func(key string) bool { return key == copiedKey })).Return(nil).Once()

	_, err := f.svc.CopyDeck(context.Background(), testDeck, testUser, uuid.New())

	require.ErrorIs(t, err, errBoom)
}
