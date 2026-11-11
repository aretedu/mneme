package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/app"
	"github.com/dev/anki/internal/platform/auth"
	"github.com/dev/anki/internal/platform/httpx"
)

func TestNewRejectsInvalidConfigBeforeConnecting(t *testing.T) {
	a, err := app.New(context.Background(), app.Config{})

	require.ErrorContains(t, err, "database url is required")
	require.Nil(t, a)
}

func TestNewReportsDatabaseConnectionError(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"ANKI_CARDS_DATABASE_URL":  "postgres://%zz",
		"ANKI_DECKS_DATABASE_URL":  "postgres://%zz",
		"ANKI_REVIEW_DATABASE_URL": "postgres://%zz",
	})
	require.NoError(t, err)

	a, err := app.New(context.Background(), cfg)

	require.ErrorContains(t, err, "connect decks database")
	require.Nil(t, a)
}

func TestHandlerAppliesMiddleware(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"ANKI_CARDS_DATABASE_URL":  "postgres://localhost/anki",
		"ANKI_DECKS_DATABASE_URL":  "postgres://localhost/anki",
		"ANKI_REVIEW_DATABASE_URL": "postgres://localhost/anki",
	})
	require.NoError(t, err)
	var seen uuid.UUID
	routes := http.NewServeMux()
	routes.HandleFunc("GET /whoami", func(w http.ResponseWriter, r *http.Request) {
		seen, _ = auth.UserID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	})
	routes.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := app.Handler(cfg, routes)
	user := uuid.New()

	t.Run("authenticated", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
		req.Header.Set("X-User-ID", user.String())
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, user, seen)
		require.NotEmpty(t, rec.Header().Get(httpx.RequestIDHeader))
		require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	})

	t.Run("anonymous", func(t *testing.T) {
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/whoami", nil))

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.NotEmpty(t, rec.Header().Get(httpx.RequestIDHeader))
	})

	t.Run("panic", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		req.Header.Set("X-User-ID", user.String())
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
		require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
	})
}
