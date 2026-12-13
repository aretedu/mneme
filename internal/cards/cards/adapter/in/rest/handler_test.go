package rest_test

import (
	"context"
	"encoding/json"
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

	"github.com/aretedu/mneme/internal/cards/cards/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/cards/config"
	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/cards/usecase/mocks"
	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/kit/auth"
)

const (
	maxBodyBytes  = 1024
	maxImageBytes = 2048
	timestamp     = "2026-11-03T12:00:00Z"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	testDeck = uuid.New()
)

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockCards) {
	t.Helper()

	cards := mocks.NewMockCards(t)
	mux := http.NewServeMux()
	rest.NewHandler(cards, config.Config{MaxBodyBytes: maxBodyBytes, MaxImageBytes: maxImageBytes}).Routes(mux)

	return mux, cards
}

func newCard(t *testing.T) domain.Card {
	t.Helper()

	card, err := domain.NewCard(uuid.New(), testUser, testDeck, "Question", "Answer", testTime)
	require.NoError(t, err)

	return card
}

func cardJSON(card domain.Card) string {
	return fmt.Sprintf(
		`{"id":%q,"userId":%q,"deckId":%q,"title":%q,"content":%q,"front":%s,"back":%s,"createdAt":%q,"updatedAt":%q,"image":null}`,
		card.ID.String(), card.UserID.String(), card.DeckID.String(), card.Title, card.Content, documentJSON(card.Front), documentJSON(card.Back), timestamp, timestamp,
	)
}

func documentJSON(doc content.Document) string {
	raw, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}

	return string(raw)
}

func errorJSON(message string) string {
	return fmt.Sprintf(`{"error":%q}`, message)
}

func newRequest(method, path, contentType, body string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return req
}

func do(mux http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := newRequest(method, path, contentType, body)
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func doJSON(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	return do(mux, method, path, "application/json", body)
}

func TestList(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	cards.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return([]domain.Card{card}, nil).Once()

	rec := doJSON(mux, http.MethodGet, "/api/cards", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	require.JSONEq(t, `{"cards":[`+cardJSON(card)+`]}`, rec.Body.String())
}

func TestListEncodesEmptyListAsArray(t *testing.T) {
	mux, cards := newMux(t)
	cards.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return(nil, nil).Once()

	rec := doJSON(mux, http.MethodGet, "/api/cards", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"cards":[]}`, rec.Body.String())
}

func TestCreate(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	cards.EXPECT().
		Create(mock.Anything, testUser, usecase.CardInput{DeckID: testDeck, Title: "Question", Content: "Answer"}).
		Return(card, nil).Once()

	rec := doJSON(mux, http.MethodPost, "/api/cards", `{"deckId":"`+testDeck.String()+`","title":"Question","content":"Answer"}`)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "/api/cards/"+card.ID.String(), rec.Header().Get("Location"))
	require.JSONEq(t, cardJSON(card), rec.Body.String())
}

func TestListFiltersByDeck(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	cards.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{DeckID: &testDeck}).
		Return([]domain.Card{card}, nil).Once()

	rec := doJSON(mux, http.MethodGet, "/api/cards?deckId="+testDeck.String(), "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"cards":[`+cardJSON(card)+`]}`, rec.Body.String())
}

func TestListRejectsInvalidDeckFilter(t *testing.T) {
	for _, raw := range []string{"nope", uuid.Nil().String()} {
		t.Run(raw, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := doJSON(mux, http.MethodGet, "/api/cards?deckId="+raw, "")

			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.JSONEq(t, errorJSON("invalid deck id"), rec.Body.String())
		})
	}
}

func TestCreateWithInvalidDeckIDIsBadRequest(t *testing.T) {
	mux, _ := newMux(t)

	rec := doJSON(mux, http.MethodPost, "/api/cards", `{"deckId":"nope","title":"Q","content":"A"}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.JSONEq(t, errorJSON("invalid JSON body"), rec.Body.String())
}

func TestGet(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()

	rec := doJSON(mux, http.MethodGet, "/api/cards/"+card.ID.String(), "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, cardJSON(card), rec.Body.String())
}

func TestUpdate(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	updated := card
	updated.Title = "Q2"
	updated.Content = "A2"
	cards.EXPECT().
		Update(mock.Anything, testUser, card.ID, usecase.CardInput{DeckID: testDeck, Title: "Q2", Content: "A2"}).
		Return(updated, nil).Once()

	rec := doJSON(mux, http.MethodPut, "/api/cards/"+card.ID.String(), `{"deckId":"`+testDeck.String()+`","title":"Q2","content":"A2"}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, cardJSON(updated), rec.Body.String())
}

func TestDelete(t *testing.T) {
	mux, cards := newMux(t)
	id := uuid.New()
	cards.EXPECT().Delete(mock.Anything, testUser, id).Return(nil).Once()

	rec := doJSON(mux, http.MethodDelete, "/api/cards/"+id.String(), "")

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Empty(t, rec.Body.String())
}

func TestUseCaseErrorsAreMappedToStatuses(t *testing.T) {
	id := uuid.New()
	path := "/api/cards/" + id.String()
	body := `{"title":"f","content":"b"}`
	input := usecase.CardInput{Title: "f", Content: "b"}

	endpoints := []struct {
		name   string
		method string
		path   string
		body   string
		expect func(cards *mocks.MockCards, err error)
	}{
		{"list", http.MethodGet, "/api/cards", "", func(c *mocks.MockCards, err error) {
			c.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return(nil, err).Once()
		}},
		{"create", http.MethodPost, "/api/cards", body, func(c *mocks.MockCards, err error) {
			c.EXPECT().Create(mock.Anything, testUser, input).Return(domain.Card{}, err).Once()
		}},
		{"get", http.MethodGet, path, "", func(c *mocks.MockCards, err error) {
			c.EXPECT().Get(mock.Anything, testUser, id).Return(domain.Card{}, err).Once()
		}},
		{"update", http.MethodPut, path, body, func(c *mocks.MockCards, err error) {
			c.EXPECT().Update(mock.Anything, testUser, id, input).Return(domain.Card{}, err).Once()
		}},
		{"delete", http.MethodDelete, path, "", func(c *mocks.MockCards, err error) {
			c.EXPECT().Delete(mock.Anything, testUser, id).Return(err).Once()
		}},
	}
	failures := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", fmt.Errorf("lookup: %w", domain.ErrNotFound), http.StatusNotFound, "card not found"},
		{"invalid", &domain.ValidationError{Message: "title is required"}, http.StatusUnprocessableEntity, "title is required"},
		{"invalid without details", fmt.Errorf("check: %w", domain.ErrInvalid), http.StatusUnprocessableEntity, "invalid card"},
		{"internal", errors.New("connection refused"), http.StatusInternalServerError, "internal server error"},
	}

	for _, endpoint := range endpoints {
		for _, failure := range failures {
			t.Run(endpoint.name+"/"+failure.name, func(t *testing.T) {
				mux, cards := newMux(t)
				endpoint.expect(cards, failure.err)

				rec := doJSON(mux, endpoint.method, endpoint.path, endpoint.body)

				require.Equal(t, failure.status, rec.Code)
				require.JSONEq(t, errorJSON(failure.message), rec.Body.String())
			})
		}
	}
}

func TestMalformedRequestsNeverReachUseCases(t *testing.T) {
	oversized := fmt.Sprintf(`{"title":%q,"content":"b"}`, strings.Repeat("x", 2*maxBodyBytes))
	tests := []struct {
		name        string
		contentType string
		body        string
		status      int
		message     string
	}{
		{"wrong content type", "text/plain", `{"title":"f","content":"b"}`, http.StatusUnsupportedMediaType, "content type must be application/json"},
		{"missing content type", "", `{"title":"f","content":"b"}`, http.StatusUnsupportedMediaType, "content type must be application/json"},
		{"malformed json", "application/json", `{"title":`, http.StatusBadRequest, "invalid JSON body"},
		{"unknown field", "application/json", `{"title":"f","content":"b","extra":1}`, http.StatusBadRequest, "invalid JSON body"},
		{"wrong field type", "application/json", `{"title":1,"content":"b"}`, http.StatusBadRequest, "invalid JSON body"},
		{"empty body", "application/json", "", http.StatusBadRequest, "request body is required"},
		{"trailing data", "application/json", `{"title":"f","content":"b"}{}`, http.StatusBadRequest, "body must contain a single JSON object"},
		{"oversized body", "application/json", oversized, http.StatusRequestEntityTooLarge, "request body is too large"},
	}

	for _, tt := range tests {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			t.Run(tt.name+"/"+method, func(t *testing.T) {
				mux, _ := newMux(t)

				path := "/api/cards"
				if method == http.MethodPut {
					path += "/" + uuid.New().String()
				}

				rec := do(mux, method, path, tt.contentType, tt.body)

				require.Equal(t, tt.status, rec.Code)
				require.JSONEq(t, errorJSON(tt.message), rec.Body.String())
			})
		}
	}
}

func TestInvalidIDIsNotFound(t *testing.T) {
	body := `{"title":"f","content":"b"}`
	tests := []struct {
		method string
		body   string
	}{
		{http.MethodGet, ""},
		{http.MethodPut, body},
		{http.MethodDelete, ""},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := doJSON(mux, tt.method, "/api/cards/not-a-uuid", tt.body)

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.JSONEq(t, errorJSON("card not found"), rec.Body.String())
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	mux, _ := newMux(t)

	rec := doJSON(mux, http.MethodPatch, "/api/cards", "")

	require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

func TestRequestsWithoutUserAreUnauthorized(t *testing.T) {
	id := uuid.New().String()
	body := `{"title":"f","content":"b"}`
	tests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/cards", ""},
		{http.MethodPost, "/api/cards", body},
		{http.MethodGet, "/api/cards/" + id, ""},
		{http.MethodPut, "/api/cards/" + id, body},
		{http.MethodDelete, "/api/cards/" + id, ""},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			mux, _ := newMux(t)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, newRequest(tt.method, tt.path, "application/json", tt.body))

			require.Equal(t, http.StatusUnauthorized, rec.Code)
			require.JSONEq(t, errorJSON("authentication required"), rec.Body.String())
		})
	}
}

func TestResponsesHaveNoSniffHeader(t *testing.T) {
	mux, cards := newMux(t)
	cards.EXPECT().List(mock.Anything, testUser, usecase.ListFilter{}).Return(nil, nil).Once()

	rec := doJSON(mux, http.MethodGet, "/api/cards", "")

	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
}
