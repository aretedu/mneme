package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/cards/domain"
	"github.com/dev/anki/internal/cards/usecase"
	"github.com/dev/anki/internal/cards/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	errBoom  = errors.New("boom")
)

func newServiceAt(t *testing.T, now time.Time) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	return usecase.NewService(repo, func() time.Time { return now }), repo
}

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()
	return newServiceAt(t, testTime)
}

func existingCard(t *testing.T) domain.Card {
	t.Helper()

	card, err := domain.NewCard(uuid.New(), testUser, "Question", "Answer", testTime)
	require.NoError(t, err)
	return card
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	var inserted domain.Card
	repo.EXPECT().Insert(ctx, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { inserted = card }).
		Return(nil).Once()

	card, err := svc.Create(ctx, testUser, usecase.CardInput{Title: "  Question ", Content: " Answer "})

	require.NoError(t, err)
	require.Equal(t, inserted, card)
	require.NotEqual(t, uuid.Nil(), card.ID)
	require.Equal(t, testUser, card.UserID)
	require.Equal(t, "Question", card.Title)
	require.Equal(t, "Answer", card.Content)
	require.Equal(t, testTime, card.CreatedAt)
	require.Equal(t, testTime, card.UpdatedAt)
}

func TestServiceCreateGeneratesDistinctIDs(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	var ids []uuid.UUID
	repo.EXPECT().Insert(ctx, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { ids = append(ids, card.ID) }).
		Return(nil).Twice()

	_, err := svc.Create(ctx, testUser, usecase.CardInput{Title: "a", Content: "b"})
	require.NoError(t, err)
	_, err = svc.Create(ctx, testUser, usecase.CardInput{Title: "a", Content: "b"})
	require.NoError(t, err)

	require.Len(t, ids, 2)
	require.NotEqual(t, ids[0], ids[1])
}

func TestServiceCreateTruncatesTimestampsToMicroseconds(t *testing.T) {
	ctx := context.Background()
	precise := time.Date(2026, 11, 3, 12, 0, 0, 123456789, time.UTC)
	svc, repo := newServiceAt(t, precise)
	repo.EXPECT().Insert(ctx, mock.Anything).Return(nil).Once()

	card, err := svc.Create(ctx, testUser, usecase.CardInput{Title: "a", Content: "b"})

	require.NoError(t, err)
	want := time.Date(2026, 11, 3, 12, 0, 0, 123456000, time.UTC)
	require.Equal(t, want, card.CreatedAt)
	require.Equal(t, want, card.UpdatedAt)
}

func TestServiceCreateInvalidInputIsNotStored(t *testing.T) {
	tests := []struct {
		name    string
		in      usecase.CardInput
		message string
	}{
		{name: "empty title", in: usecase.CardInput{Title: "", Content: "b"}, message: "title is required"},
		{name: "blank content", in: usecase.CardInput{Title: "a", Content: "  "}, message: "content is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newService(t)

			_, err := svc.Create(context.Background(), testUser, tt.in)

			require.ErrorIs(t, err, domain.ErrInvalid)
			require.EqualError(t, err, tt.message)
			repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
		})
	}
}

func TestServiceCreateRequiresUser(t *testing.T) {
	svc, repo := newService(t)

	_, err := svc.Create(context.Background(), uuid.Nil(), usecase.CardInput{Title: "a", Content: "b"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.EqualError(t, err, "user id is required")
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceCreateRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	repo.EXPECT().Insert(ctx, mock.Anything).Return(errBoom).Once()

	_, err := svc.Create(ctx, testUser, usecase.CardInput{Title: "a", Content: "b"})

	require.ErrorIs(t, err, errBoom)
	require.NotErrorIs(t, err, domain.ErrInvalid)
}

func TestServiceGet(t *testing.T) {
	ctx := context.Background()
	card := existingCard(t)

	t.Run("found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(ctx, testUser, card.ID).Return(card, nil).Once()

		got, err := svc.Get(ctx, testUser, card.ID)

		require.NoError(t, err)
		require.Equal(t, card, got)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(ctx, testUser, card.ID).Return(domain.Card{}, domain.ErrNotFound).Once()

		_, err := svc.Get(ctx, testUser, card.ID)

		require.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestServiceList(t *testing.T) {
	ctx := context.Background()

	t.Run("returns cards", func(t *testing.T) {
		svc, repo := newService(t)
		cards := []domain.Card{existingCard(t), existingCard(t)}
		repo.EXPECT().List(ctx, testUser).Return(cards, nil).Once()

		got, err := svc.List(ctx, testUser)

		require.NoError(t, err)
		require.Equal(t, cards, got)
	})

	t.Run("repository failure", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().List(ctx, testUser).Return(nil, errBoom).Once()

		_, err := svc.List(ctx, testUser)

		require.ErrorIs(t, err, errBoom)
	})
}

func TestServiceUpdate(t *testing.T) {
	ctx := context.Background()
	later := testTime.Add(time.Hour)
	svc, repo := newServiceAt(t, later)
	existing := existingCard(t)
	var saved domain.Card
	repo.EXPECT().Get(ctx, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(ctx, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { saved = card }).
		Return(nil).Once()

	updated, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{Title: " New ", Content: "Text"})

	require.NoError(t, err)
	require.Equal(t, saved, updated)
	require.Equal(t, existing.ID, updated.ID)
	require.Equal(t, testUser, updated.UserID)
	require.Equal(t, "New", updated.Title)
	require.Equal(t, "Text", updated.Content)
	require.Equal(t, testTime, updated.CreatedAt)
	require.Equal(t, later, updated.UpdatedAt)
}

func TestServiceUpdateInvalidInputIsNotStored(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	existing := existingCard(t)
	repo.EXPECT().Get(ctx, testUser, existing.ID).Return(existing, nil).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{Title: " ", Content: "x"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceUpdateNotFound(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().Get(ctx, testUser, id).Return(domain.Card{}, domain.ErrNotFound).Once()

	_, err := svc.Update(ctx, testUser, id, usecase.CardInput{Title: "f", Content: "b"})

	require.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceUpdateRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	existing := existingCard(t)
	repo.EXPECT().Get(ctx, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(ctx, mock.Anything).Return(errBoom).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{Title: "f", Content: "b"})

	require.ErrorIs(t, err, errBoom)
}

func TestServiceDelete(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	tests := []struct {
		name string
		err  error
	}{
		{name: "deleted", err: nil},
		{name: "not found", err: domain.ErrNotFound},
		{name: "repository failure", err: errBoom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newService(t)
			repo.EXPECT().Delete(ctx, testUser, id).Return(tt.err).Once()

			err := svc.Delete(ctx, testUser, id)

			if tt.err == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.err)
		})
	}
}
