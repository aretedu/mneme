package cards_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards"
	"github.com/aretedu/mneme-cards/internal/cards/config"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/cards/usecase/mocks"
	"github.com/aretedu/mneme-kit/auth"
)

var (
	testTime   = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser   = uuid.New()
	testDeck   = uuid.New()
	testConfig = config.Config{MaxBodyBytes: 1024, MaxImageBytes: 1 << 20, DatabaseURL: "postgres://unused"}
)

func fixedClock() time.Time {
	return testTime
}

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockRepository) {
	t.Helper()

	repo := mocks.NewMockRepository(t)
	decks := mocks.NewMockDecks(t)
	decks.EXPECT().Exists(mock.Anything, testUser, testDeck).Return(true, nil).Maybe()
	module, err := cards.NewWith(testConfig, repo, decks, mocks.NewMockFiles(t), mocks.NewMockImageProcessor(t), fixedClock, testPlugins(t))
	require.NoError(t, err)

	mux := http.NewServeMux()
	module.Routes(mux)

	return mux, repo
}

func do(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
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
	module, err := cards.New(config.Config{}, nil, nil, nil, nil, nil)

	require.ErrorContains(t, err, "database url is required")
	require.Nil(t, module)
}

func TestNewWithRejectsInvalidConfig(t *testing.T) {
	module, err := cards.NewWith(config.Config{}, mocks.NewMockRepository(t), mocks.NewMockDecks(t), mocks.NewMockFiles(t), mocks.NewMockImageProcessor(t), fixedClock, testPlugins(t))

	require.Error(t, err)
	require.Nil(t, module)
}

func TestListGoesThroughToRepository(t *testing.T) {
	mux, repo := newMux(t)
	card, err := domain.NewCard(uuid.New(), testUser, testDeck, "Question", "Answer", testTime)
	require.NoError(t, err)
	repo.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return([]domain.Card{card}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/cards", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), card.ID.String())
	require.Contains(t, rec.Body.String(), `"title":"Question"`)
}

func TestCreateStoresNormalizedCardWithClockTime(t *testing.T) {
	mux, repo := newMux(t)

	var stored domain.Card
	repo.EXPECT().Insert(mock.Anything, mock.Anything).
		Run(func(_ context.Context, card domain.Card) { stored = card }).
		Return(nil).Once()

	rec := do(mux, http.MethodPost, "/api/cards", `{"deckId":"`+testDeck.String()+`","title":"  Question ","content":" Answer "}`)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.NotEqual(t, uuid.Nil(), stored.ID)
	require.Equal(t, testUser, stored.UserID)
	require.Equal(t, testDeck, stored.DeckID)
	require.Equal(t, "Question", stored.Title)
	require.Equal(t, "Answer", stored.Content)
	require.Equal(t, testTime, stored.CreatedAt)
	require.Equal(t, "/api/cards/"+stored.ID.String(), rec.Header().Get("Location"))
}

func TestRepositoryFailureBecomesInternalError(t *testing.T) {
	mux, repo := newMux(t)
	repo.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return(nil, io.ErrUnexpectedEOF).Once()

	rec := do(mux, http.MethodGet, "/api/cards", "")

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
}
