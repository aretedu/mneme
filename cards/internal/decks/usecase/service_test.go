package usecase_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/decks/usecase"
	"github.com/aretedu/mneme-cards/internal/decks/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	errBoom  = errors.New("boom")
)

func newServiceAt(t *testing.T, now time.Time) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	n := 0
	secret := func() string {
		n++
		return fmt.Sprintf("token-part-%02d", n)
	}

	return usecase.NewService(repo, func() time.Time { return now }, secret), repo
}

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()
	return newServiceAt(t, testTime)
}

func existingDeck(t *testing.T) domain.Deck {
	t.Helper()

	deck, err := domain.NewDeck(uuid.New(), testUser, "Go", "basics", testTime)
	require.NoError(t, err)

	return deck
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)

	var inserted domain.Deck
	repo.EXPECT().Insert(mock.Anything, mock.Anything).
		Run(func(_ context.Context, deck domain.Deck) { inserted = deck }).
		Return(nil).Once()

	deck, err := svc.Create(ctx, testUser, usecase.DeckInput{Name: " Go ", Description: " basics "})

	require.NoError(t, err)
	require.Equal(t, inserted, deck)
	require.NotEqual(t, uuid.Nil(), deck.ID)
	require.Equal(t, testUser, deck.UserID)
	require.Equal(t, "Go", deck.Name)
	require.Equal(t, "basics", deck.Description)
	require.Equal(t, testTime, deck.CreatedAt)
	require.Equal(t, testTime, deck.UpdatedAt)
}

func TestServiceCreateTruncatesTimestampsToMicroseconds(t *testing.T) {
	ctx := context.Background()
	svc, repo := newServiceAt(t, time.Date(2026, 11, 3, 12, 0, 0, 123456789, time.UTC))
	repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(nil).Once()

	deck, err := svc.Create(ctx, testUser, usecase.DeckInput{Name: "Go"})

	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 11, 3, 12, 0, 0, 123456000, time.UTC), deck.CreatedAt)
}

func TestServiceCreateInvalidInputIsNotStored(t *testing.T) {
	svc, repo := newService(t)

	_, err := svc.Create(context.Background(), testUser, usecase.DeckInput{Name: " "})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.EqualError(t, err, "name is required")
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceCreateRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(errBoom).Once()

	_, err := svc.Create(ctx, testUser, usecase.DeckInput{Name: "Go"})

	require.ErrorIs(t, err, errBoom)
}

func TestServiceGet(t *testing.T) {
	ctx := context.Background()
	deck := existingDeck(t)

	t.Run("found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()

		got, err := svc.Get(ctx, testUser, deck.ID)

		require.NoError(t, err)
		require.Equal(t, deck, got)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(domain.Deck{}, domain.ErrNotFound).Once()

		_, err := svc.Get(ctx, testUser, deck.ID)

		require.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestServiceList(t *testing.T) {
	ctx := context.Background()

	t.Run("returns decks", func(t *testing.T) {
		svc, repo := newService(t)
		decks := []domain.Deck{existingDeck(t), existingDeck(t)}
		repo.EXPECT().List(mock.Anything, testUser).Return(decks, nil).Once()

		got, err := svc.List(ctx, testUser)

		require.NoError(t, err)
		require.Equal(t, decks, got)
	})

	t.Run("repository failure", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().List(mock.Anything, testUser).Return(nil, errBoom).Once()

		_, err := svc.List(ctx, testUser)

		require.ErrorIs(t, err, errBoom)
	})
}

func TestServiceUpdate(t *testing.T) {
	ctx := context.Background()
	later := testTime.Add(time.Hour)
	svc, repo := newServiceAt(t, later)
	existing := existingDeck(t)

	var saved domain.Deck
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).
		Run(func(_ context.Context, deck domain.Deck) { saved = deck }).
		Return(nil).Once()

	updated, err := svc.Update(ctx, testUser, existing.ID, usecase.DeckInput{Name: " Rust "})

	require.NoError(t, err)
	require.Equal(t, saved, updated)
	require.Equal(t, existing.ID, updated.ID)
	require.Equal(t, "Rust", updated.Name)
	require.Empty(t, updated.Description)
	require.Equal(t, testTime, updated.CreatedAt)
	require.Equal(t, later, updated.UpdatedAt)
}

func TestServiceUpdateInvalidInputIsNotStored(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	existing := existingDeck(t)
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.DeckInput{Name: ""})

	require.ErrorIs(t, err, domain.ErrInvalid)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceUpdateNotFound(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Deck{}, domain.ErrNotFound).Once()

	_, err := svc.Update(ctx, testUser, id, usecase.DeckInput{Name: "Go"})

	require.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceDeleteRunsHooksBeforeDeleting(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)

	var calls []string
	svc.OnDelete(func(_ context.Context, userID, deckID uuid.UUID) error {
		require.Equal(t, testUser, userID)
		require.Equal(t, deck.ID, deckID)
		calls = append(calls, "first")

		return nil
	})
	svc.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error {
		calls = append(calls, "second")
		return nil
	})
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	repo.EXPECT().Delete(mock.Anything, testUser, deck.ID).
		Run(func(context.Context, uuid.UUID, uuid.UUID) { calls = append(calls, "delete") }).
		Return(nil).Once()

	require.NoError(t, svc.Delete(ctx, testUser, deck.ID))
	require.Equal(t, []string{"first", "second", "delete"}, calls)
}

func TestServiceDeleteMissingDeckSkipsHooks(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	id := uuid.New()
	svc.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error {
		t.Fatal("hook must not run")
		return nil
	})
	repo.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Deck{}, domain.ErrNotFound).Once()

	err := svc.Delete(ctx, testUser, id)

	require.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
}

func TestServiceDeleteHookFailureKeepsDeck(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)
	svc.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error { return errBoom })
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()

	err := svc.Delete(ctx, testUser, deck.ID)

	require.ErrorIs(t, err, errBoom)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
}

func TestServiceDeleteRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	repo.EXPECT().Delete(mock.Anything, testUser, deck.ID).Return(errBoom).Once()

	require.ErrorIs(t, svc.Delete(ctx, testUser, deck.ID), errBoom)
}

func TestServiceExists(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	tests := []struct {
		name string
		ok   bool
		err  error
	}{
		{name: "exists", ok: true},
		{name: "missing", ok: false},
		{name: "repository failure", err: errBoom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newService(t)
			repo.EXPECT().Exists(mock.Anything, testUser, id).Return(tt.ok, tt.err).Once()

			ok, err := svc.Exists(ctx, testUser, id)

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.ok, ok)
		})
	}
}

func TestServiceDeleteLogsEvent(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	ctx := context.Background()
	svc, repo := newService(t)
	deck := existingDeck(t)
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	repo.EXPECT().Delete(mock.Anything, testUser, deck.ID).Return(nil).Once()

	require.NoError(t, svc.Delete(ctx, testUser, deck.ID))

	var entry map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	require.Equal(t, "deck deleted", entry["msg"])
	require.Equal(t, deck.ID.String(), entry["deck_id"])
}
