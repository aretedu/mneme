package decks_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/decks"
	"github.com/aretedu/mneme-cards/internal/decks/config"
	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/decks/usecase/mocks"
	"github.com/aretedu/mneme-kit/auth"
)

var (
	testTime   = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser   = uuid.New()
	testConfig = config.Config{MaxBodyBytes: 1024, DatabaseURL: "postgres://unused"}
)

func fixedClock() time.Time {
	return testTime
}

func newModule(t *testing.T) (*decks.Module, *mocks.MockRepository) {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	module, err := decks.NewWith(testConfig, repo, fixedClock, func() string { return "token-part-for-tests" })
	require.NoError(t, err)

	return module, repo
}

func do(module *decks.Module, method, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	module.Routes(mux)

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)

	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	module, err := decks.New(config.Config{}, nil)

	require.ErrorContains(t, err, "database url is required")
	require.Nil(t, module)
}

func TestCreateStoresNormalizedDeckWithClockTime(t *testing.T) {
	module, repo := newModule(t)

	var stored domain.Deck
	repo.EXPECT().Insert(mock.Anything, mock.Anything).
		Run(func(_ context.Context, deck domain.Deck) { stored = deck }).
		Return(nil).Once()

	rec := do(module, http.MethodPost, "/api/decks", `{"name":" Go "}`)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, testUser, stored.UserID)
	require.Equal(t, "Go", stored.Name)
	require.Equal(t, testTime, stored.CreatedAt)
}

func TestExistsGoesThroughToRepository(t *testing.T) {
	module, repo := newModule(t)
	id := uuid.New()
	repo.EXPECT().Exists(mock.Anything, testUser, id).Return(true, nil).Once()

	ok, err := module.Exists(context.Background(), testUser, id)

	require.NoError(t, err)
	require.True(t, ok)
}

func TestDeleteRunsRegisteredHooks(t *testing.T) {
	module, repo := newModule(t)
	deck, err := domain.NewDeck(uuid.New(), testUser, "Go", "", testTime)
	require.NoError(t, err)

	var released uuid.UUID
	module.OnDelete(func(_ context.Context, _, deckID uuid.UUID) error {
		released = deckID
		return nil
	})
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()
	repo.EXPECT().Delete(mock.Anything, testUser, deck.ID).Return(nil).Once()

	rec := do(module, http.MethodDelete, "/api/decks/"+deck.ID.String(), "")

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, deck.ID, released)
}

func TestDeleteHookFailureBecomesInternalError(t *testing.T) {
	module, repo := newModule(t)
	deck, err := domain.NewDeck(uuid.New(), testUser, "Go", "", testTime)
	require.NoError(t, err)
	module.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error { return errors.New("cards unavailable") })
	repo.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()

	rec := do(module, http.MethodDelete, "/api/decks/"+deck.ID.String(), "")

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
