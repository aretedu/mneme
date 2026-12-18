package usecase_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/cards/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	testDeck = uuid.New()
	errBoom  = errors.New("boom")
)

func newServiceAt(t *testing.T, now time.Time) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()

	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()

	return newServiceWith(t, now, decks)
}

func newServiceWith(t *testing.T, now time.Time, decks usecase.Decks) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	repo.EXPECT().ImagesOf(mock.Anything, mock.Anything).Return(nil, nil).Maybe()
	repo.EXPECT().ImageFilesByDeck(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	return usecase.NewService(repo, decks, mocks.NewMockFiles(t), mocks.NewMockImageProcessor(t), func() time.Time { return now }, testPlugins(t)), repo
}

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()
	return newServiceAt(t, testTime)
}

func existingCard(t *testing.T) domain.Card {
	t.Helper()

	card, err := domain.NewCard(uuid.New(), testUser, testDeck, "Question", "Answer", testTime)
	require.NoError(t, err)

	return card
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)

	var inserted domain.Card
	repo.EXPECT().Insert(mock.Anything, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { inserted = card }).
		Return(nil).Once()

	card, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "  Question ", Content: " Answer "})

	require.NoError(t, err)
	require.Equal(t, inserted, card)
	require.NotEqual(t, uuid.Nil(), card.ID)
	require.Equal(t, testUser, card.UserID)
	require.Equal(t, testDeck, card.DeckID)
	require.Equal(t, "Question", card.Title)
	require.Equal(t, "Answer", card.Content)
	require.Equal(t, testTime, card.CreatedAt)
	require.Equal(t, testTime, card.UpdatedAt)
}

func TestServiceCreateGeneratesDistinctIDs(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)

	var ids []uuid.UUID
	repo.EXPECT().Insert(mock.Anything, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { ids = append(ids, card.ID) }).
		Return(nil).Twice()

	_, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})
	require.NoError(t, err)
	_, err = svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})
	require.NoError(t, err)

	require.Len(t, ids, 2)
	require.NotEqual(t, ids[0], ids[1])
}

func TestServiceCreateTruncatesTimestampsToMicroseconds(t *testing.T) {
	ctx := context.Background()
	precise := time.Date(2026, 11, 3, 12, 0, 0, 123456789, time.UTC)
	svc, repo := newServiceAt(t, precise)
	repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(nil).Once()

	card, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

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
		{name: "empty title", in: usecase.CardInput{DeckID: testDeck, Title: "", Content: "b"}, message: "title is required"},
		{name: "blank content", in: usecase.CardInput{DeckID: testDeck, Title: "a", Content: "  "}, message: "content is required"},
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

	_, err := svc.Create(context.Background(), uuid.Nil(), usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.EqualError(t, err, "user id is required")
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceCreateRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(errBoom).Once()

	_, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

	require.ErrorIs(t, err, errBoom)
	require.NotErrorIs(t, err, domain.ErrInvalid)
}

func TestServiceGet(t *testing.T) {
	ctx := context.Background()
	card := existingCard(t)

	t.Run("found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()

		got, err := svc.Get(ctx, testUser, card.ID)

		require.NoError(t, err)
		require.Equal(t, card, got)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().Get(mock.Anything, testUser, card.ID).Return(domain.Card{}, domain.ErrNotFound).Once()

		_, err := svc.Get(ctx, testUser, card.ID)

		require.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestServiceList(t *testing.T) {
	ctx := context.Background()

	t.Run("returns cards", func(t *testing.T) {
		svc, repo := newService(t)
		cards := []domain.Card{existingCard(t), existingCard(t)}
		filter := usecase.ListFilter{DeckID: &testDeck}
		repo.EXPECT().List(mock.Anything, testUser, filter).Return(cards, nil).Once()

		got, err := svc.List(ctx, testUser, filter)

		require.NoError(t, err)
		require.Equal(t, cards, got)
	})

	t.Run("repository failure", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return(nil, errBoom).Once()

		_, err := svc.List(ctx, testUser, usecase.ListFilter{})

		require.ErrorIs(t, err, errBoom)
	})
}

func TestServiceUpdate(t *testing.T) {
	ctx := context.Background()
	later := testTime.Add(time.Hour)
	svc, repo := newServiceAt(t, later)
	existing := existingCard(t)

	var saved domain.Card
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { saved = card }).
		Return(nil).Once()

	updated, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: testDeck, Title: " New ", Content: "Text"})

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
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: testDeck, Title: " ", Content: "x"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceUpdateNotFound(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Card{}, domain.ErrNotFound).Once()

	_, err := svc.Update(ctx, testUser, id, usecase.CardInput{DeckID: testDeck, Title: "f", Content: "b"})

	require.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceUpdateRepositoryFailure(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	existing := existingCard(t)
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).Return(errBoom).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: testDeck, Title: "f", Content: "b"})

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
			repo.EXPECT().Delete(mock.Anything, testUser, id).Return(tt.err).Once()

			err := svc.Delete(ctx, testUser, id)

			if tt.err == nil {
				require.NoError(t, err)
				return
			}

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestServiceCreateMissingDeckIsInvalid(t *testing.T) {
	ctx := context.Background()
	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(false, nil).Once()
	svc, repo := newServiceWith(t, testTime, decks)

	_, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.EqualError(t, err, "deck not found")
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceCreateDeckLookupFailure(t *testing.T) {
	ctx := context.Background()
	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(false, errBoom).Once()
	svc, repo := newServiceWith(t, testTime, decks)

	_, err := svc.Create(ctx, testUser, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

	require.ErrorIs(t, err, errBoom)
	require.NotErrorIs(t, err, domain.ErrInvalid)
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceCreateRequiresDeck(t *testing.T) {
	svc, repo := newService(t)

	_, err := svc.Create(context.Background(), testUser, usecase.CardInput{Title: "a", Content: "b"})

	require.EqualError(t, err, "deck id is required")
	repo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
}

func TestServiceUpdateMovesCardToExistingDeck(t *testing.T) {
	ctx := context.Background()
	target := uuid.New()
	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, testUser, target).Return(true, nil).Once()
	svc, repo := newServiceWith(t, testTime, decks)
	existing := existingCard(t)
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil).Once()

	updated, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: target, Title: "a", Content: "b"})

	require.NoError(t, err)
	require.Equal(t, target, updated.DeckID)
}

func TestServiceUpdateSameDeckSkipsDeckLookup(t *testing.T) {
	ctx := context.Background()
	svc, repo := newServiceWith(t, testTime, mocks.NewMockDecks(t))
	existing := existingCard(t)
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: testDeck, Title: "a", Content: "b"})

	require.NoError(t, err)
}

func TestServiceUpdateToMissingDeckIsNotStored(t *testing.T) {
	ctx := context.Background()
	target := uuid.New()
	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, testUser, target).Return(false, nil).Once()
	svc, repo := newServiceWith(t, testTime, decks)
	existing := existingCard(t)
	repo.EXPECT().Get(mock.Anything, testUser, existing.ID).Return(existing, nil).Once()

	_, err := svc.Update(ctx, testUser, existing.ID, usecase.CardInput{DeckID: target, Title: "a", Content: "b"})

	require.EqualError(t, err, "deck not found")
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestServiceDeleteRunsHooksBeforeDeleting(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	id := uuid.New()

	var calls []string
	svc.OnDelete(func(_ context.Context, userID uuid.UUID, ids []uuid.UUID) error {
		require.Equal(t, testUser, userID)
		require.Equal(t, []uuid.UUID{id}, ids)
		calls = append(calls, "hook")

		return nil
	})
	repo.EXPECT().Delete(mock.Anything, testUser, id).
		Run(func(context.Context, uuid.UUID, uuid.UUID) { calls = append(calls, "delete") }).
		Return(nil).Once()

	require.NoError(t, svc.Delete(ctx, testUser, id))
	require.Equal(t, []string{"hook", "delete"}, calls)
}

func TestServiceDeleteHookFailureKeepsCard(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	svc.OnDelete(func(context.Context, uuid.UUID, []uuid.UUID) error { return errBoom })

	err := svc.Delete(ctx, testUser, uuid.New())

	require.ErrorIs(t, err, errBoom)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
}

func TestServiceDeleteByDeck(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	ids := []uuid.UUID{uuid.New(), uuid.New()}

	var released []uuid.UUID
	svc.OnDelete(func(_ context.Context, _ uuid.UUID, got []uuid.UUID) error {
		released = got
		return nil
	})
	repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return(ids, nil).Once()
	repo.EXPECT().DeleteByDeck(mock.Anything, testUser, testDeck).Return(nil).Once()

	require.NoError(t, svc.DeleteByDeck(ctx, testUser, testDeck))
	require.Equal(t, ids, released)
}

func TestServiceDeleteByEmptyDeckDoesNothing(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(t)
	svc.OnDelete(func(context.Context, uuid.UUID, []uuid.UUID) error {
		t.Fatal("hook must not run")
		return nil
	})
	repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{}, nil).Once()

	require.NoError(t, svc.DeleteByDeck(ctx, testUser, testDeck))
	repo.AssertNotCalled(t, "DeleteByDeck", mock.Anything, mock.Anything, mock.Anything)
}

func TestServiceDeleteByDeckFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("listing", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return(nil, errBoom).Once()

		require.ErrorIs(t, svc.DeleteByDeck(ctx, testUser, testDeck), errBoom)
	})

	t.Run("hook", func(t *testing.T) {
		svc, repo := newService(t)
		svc.OnDelete(func(context.Context, uuid.UUID, []uuid.UUID) error { return errBoom })
		repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{uuid.New()}, nil).Once()

		require.ErrorIs(t, svc.DeleteByDeck(ctx, testUser, testDeck), errBoom)
		repo.AssertNotCalled(t, "DeleteByDeck", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("deleting", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{uuid.New()}, nil).Once()
		repo.EXPECT().DeleteByDeck(mock.Anything, testUser, testDeck).Return(errBoom).Once()

		require.ErrorIs(t, svc.DeleteByDeck(ctx, testUser, testDeck), errBoom)
	})
}

func TestServiceDeleteByDeckLogsEvent(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	ctx := context.Background()
	svc, repo := newService(t)
	repo.EXPECT().ListIDsByDeck(mock.Anything, testUser, testDeck).Return([]uuid.UUID{uuid.New(), uuid.New()}, nil).Once()
	repo.EXPECT().DeleteByDeck(mock.Anything, testUser, testDeck).Return(nil).Once()

	require.NoError(t, svc.DeleteByDeck(ctx, testUser, testDeck))

	var entry map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	require.Equal(t, "deck cards deleted", entry["msg"])
	require.Equal(t, testDeck.String(), entry["deck_id"])
	require.EqualValues(t, 2, entry["cards"])
}

func TestServiceMoveMany(t *testing.T) {
	svc, repo := newService(t)
	ctx := context.Background()
	target := uuid.New()
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	repo.EXPECT().MoveToDeck(mock.Anything, testUser, testDeck, target, ids, testTime).Return(2, nil).Once()

	moved, err := svc.MoveMany(ctx, testUser, testDeck, target, ids)
	require.NoError(t, err)
	require.Equal(t, 2, moved)

	moved, err = svc.MoveMany(ctx, testUser, testDeck, testDeck, ids)
	require.NoError(t, err)
	require.Zero(t, moved)
}
