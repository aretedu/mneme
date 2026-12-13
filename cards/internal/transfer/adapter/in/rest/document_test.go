package rest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
	"github.com/aretedu/mneme-kit/auth"
)

func send(mux http.Handler, method, path, contentType, version, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))

	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if version != "" {
		req.Header.Set("If-Match", version)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestGetDocumentSetsVersion(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	transfer.EXPECT().Document(mock.Anything, testUser, deckID).Return(usecase.Document{Body: []byte(`{"cards":[]}`), Version: `"v1"`}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+deckID.String()+"/document", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, `"v1"`, rec.Header().Get("ETag"))
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.JSONEq(t, `{"cards":[]}`, rec.Body.String())
}

func TestPlanDocument(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	gone := uuid.New()
	transfer.EXPECT().PlanDocument(mock.Anything, testUser, deckID, []byte(`{}`), `"v1"`).
		Return(usecase.Plan{Created: 1, Deleted: []usecase.PlanCard{{ID: gone, Question: "q"}}}, nil).Once()

	rec := send(mux, http.MethodPost, "/api/decks/"+deckID.String()+"/document/plan", "application/json", `"v1"`, `{}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"renamed":false,"descriptionChanged":false,"created":1,"updated":0,"deleted":[{"id":"`+gone.String()+`","question":"q"}],"imagesRemoved":0,"imagesAdded":0,"unchanged":0}`, rec.Body.String())
}

func TestApplyDocument(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	transfer.EXPECT().ApplyDocument(mock.Anything, testUser, deckID, []byte(`{}`), `"v1"`).
		Return(usecase.Plan{Updated: 2}, usecase.Document{Body: []byte(`{"cards":[]}`), Version: `"v2"`}, nil).Once()

	rec := send(mux, http.MethodPut, "/api/decks/"+deckID.String()+"/document", "application/json; charset=utf-8", `"v1"`, `{}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, `"v2"`, rec.Header().Get("ETag"))
	require.Contains(t, rec.Body.String(), `"version":"\"v2\""`)
	require.Contains(t, rec.Body.String(), `"document":{"cards":[]}`)
}

func TestDocumentErrors(t *testing.T) {
	deckID := uuid.New()
	path := "/api/decks/" + deckID.String() + "/document"

	t.Run("stale", func(t *testing.T) {
		mux, transfer := newMux(t)
		transfer.EXPECT().ApplyDocument(mock.Anything, testUser, deckID, mock.Anything, `"old"`).Return(usecase.Plan{}, usecase.Document{}, usecase.ErrStale).Once()

		require.Equal(t, http.StatusPreconditionFailed, send(mux, http.MethodPut, path, "application/json", `"old"`, `{}`).Code)
	})
	t.Run("no version", func(t *testing.T) {
		mux, transfer := newMux(t)
		transfer.EXPECT().ApplyDocument(mock.Anything, testUser, deckID, mock.Anything, "").Return(usecase.Plan{}, usecase.Document{}, usecase.ErrNoVersion).Once()

		require.Equal(t, http.StatusPreconditionRequired, send(mux, http.MethodPut, path, "application/json", "", `{}`).Code)
	})
	t.Run("wrong content type", func(t *testing.T) {
		mux, _ := newMux(t)

		require.Equal(t, http.StatusUnsupportedMediaType, send(mux, http.MethodPut, path, "text/plain", `"v"`, `{}`).Code)
	})
	t.Run("too large", func(t *testing.T) {
		mux, _ := newMux(t)

		require.Equal(t, http.StatusRequestEntityTooLarge, send(mux, http.MethodPut, path, "application/json", `"v"`, strings.Repeat("x", 65)).Code)
	})
}
