package rest_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/decks/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/decks/config"
	"github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/decks/usecase"
	"github.com/aretedu/mneme/internal/cards/decks/usecase/mocks"
	"github.com/aretedu/mneme/kit/auth"
)

const timestamp = "2026-11-03T12:00:00Z"

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
)

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockDecks) {
	t.Helper()
	decks := mocks.NewMockDecks(t)
	mux := http.NewServeMux()
	rest.NewHandler(decks, config.Config{MaxBodyBytes: 1024}).Routes(mux)

	return mux, decks
}

func newDeck(t *testing.T) domain.Deck {
	t.Helper()
	deck, err := domain.NewDeck(uuid.New(), testUser, "Go", "basics", testTime)
	require.NoError(t, err)

	return deck
}

func deckJSON(deck domain.Deck) string {
	return fmt.Sprintf(
		`{"id":%q,"userId":%q,"name":%q,"description":%q,"visibility":"private","publishedAt":null,"origin":null,"copies":0,"folderId":null,"aiLocked":false,"createdAt":%q,"updatedAt":%q}`,
		deck.ID.String(), deck.UserID.String(), deck.Name, deck.Description, timestamp, timestamp,
	)
}

func errorJSON(message string) string {
	return fmt.Sprintf(`{"error":%q}`, message)
}

func newRequest(method, path, body string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	req.Header.Set("Content-Type", "application/json")

	return req
}

func do(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := newRequest(method, path, body)
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestList(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	decks.EXPECT().List(mock.Anything, testUser).Return([]domain.Deck{deck}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"decks":[`+deckJSON(deck)+`]}`, rec.Body.String())
}

func TestListEncodesEmptyListAsArray(t *testing.T) {
	mux, decks := newMux(t)
	decks.EXPECT().List(mock.Anything, testUser).Return(nil, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"decks":[]}`, rec.Body.String())
}

func TestCreate(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	decks.EXPECT().
		Create(mock.Anything, testUser, usecase.DeckInput{Name: "Go", Description: "basics"}).
		Return(deck, nil).Once()

	rec := do(mux, http.MethodPost, "/api/decks", `{"name":"Go","description":"basics"}`)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "/api/decks/"+deck.ID.String(), rec.Header().Get("Location"))
	require.JSONEq(t, deckJSON(deck), rec.Body.String())
}

func TestCreateWithoutDescription(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	decks.EXPECT().Create(mock.Anything, testUser, usecase.DeckInput{Name: "Go"}).Return(deck, nil).Once()

	rec := do(mux, http.MethodPost, "/api/decks", `{"name":"Go"}`)

	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestGet(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	decks.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+deck.ID.String(), "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, deckJSON(deck), rec.Body.String())
}

func TestUpdate(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	updated := deck
	updated.Name = "Rust"
	decks.EXPECT().
		Update(mock.Anything, testUser, deck.ID, usecase.DeckInput{Name: "Rust", Description: "basics"}).
		Return(updated, nil).Once()

	rec := do(mux, http.MethodPut, "/api/decks/"+deck.ID.String(), `{"name":"Rust","description":"basics"}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, deckJSON(updated), rec.Body.String())
}

func TestDelete(t *testing.T) {
	mux, decks := newMux(t)
	id := uuid.New()
	decks.EXPECT().Delete(mock.Anything, testUser, id).Return(nil).Once()

	rec := do(mux, http.MethodDelete, "/api/decks/"+id.String(), "")

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Empty(t, rec.Body.String())
}

func TestUseCaseErrorsAreMappedToStatuses(t *testing.T) {
	id := uuid.New()
	failures := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", fmt.Errorf("lookup: %w", domain.ErrNotFound), http.StatusNotFound, "deck not found"},
		{"invalid", &domain.ValidationError{Message: "name is required"}, http.StatusUnprocessableEntity, "name is required"},
		{"invalid without details", fmt.Errorf("check: %w", domain.ErrInvalid), http.StatusUnprocessableEntity, "invalid deck"},
		{"internal", errors.New("connection refused"), http.StatusInternalServerError, "internal server error"},
	}

	for _, failure := range failures {
		t.Run(failure.name, func(t *testing.T) {
			mux, decks := newMux(t)
			decks.EXPECT().Update(mock.Anything, testUser, id, usecase.DeckInput{Name: "Go"}).
				Return(domain.Deck{}, failure.err).Once()

			rec := do(mux, http.MethodPut, "/api/decks/"+id.String(), `{"name":"Go"}`)

			require.Equal(t, failure.status, rec.Code)
			require.JSONEq(t, errorJSON(failure.message), rec.Body.String())
		})
	}
}

func TestMalformedBodyNeverReachesUseCase(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPost, "/api/decks", `{"name":"Go","title":"x"}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.JSONEq(t, errorJSON("invalid JSON body"), rec.Body.String())
}

func TestInvalidIDIsNotFound(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := do(mux, method, "/api/decks/not-a-uuid", `{"name":"Go"}`)

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.JSONEq(t, errorJSON("deck not found"), rec.Body.String())
		})
	}
}

func TestRequestsWithoutUserAreUnauthorized(t *testing.T) {
	id := uuid.New().String()
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/decks"},
		{http.MethodPost, "/api/decks"},
		{http.MethodGet, "/api/decks/" + id},
		{http.MethodPut, "/api/decks/" + id},
		{http.MethodDelete, "/api/decks/" + id},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			mux, _ := newMux(t)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, newRequest(tt.method, tt.path, `{"name":"Go"}`))

			require.Equal(t, http.StatusUnauthorized, rec.Code)
			require.JSONEq(t, errorJSON("authentication required"), rec.Body.String())
		})
	}
}
