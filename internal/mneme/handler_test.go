package mneme_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/mneme"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/logging"
	"github.com/aretedu/mneme/kit/service"
)

func cardsRoutes(seen *uuid.UUID) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/cards/{id}", func(w http.ResponseWriter, r *http.Request) {
		*seen, _ = auth.UserID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/decks/panic", func(http.ResponseWriter, *http.Request) { panic("boom") })

	return mneme.SignedIn(service.Auth{UserIDHeader: "X-User-ID", RoleHeader: "X-User-Role"})(httpx.Routes(mux))
}

func get(h http.Handler, path string, user *uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, http.NoBody)
	if user != nil {
		req.Header.Set("X-User-ID", user.String())
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func TestHandlerRoutesByPrefixAndAppliesMiddleware(t *testing.T) {
	var seen uuid.UUID

	h := mneme.Handler(mneme.Routes{Cards: cardsRoutes(&seen)})
	user := uuid.New()

	t.Run("authenticated", func(t *testing.T) {
		rec := get(h, "/api/cards/42", &user)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, user, seen)
		require.NotEmpty(t, rec.Header().Get(httpx.RequestIDHeader))
		require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	})

	t.Run("anonymous", func(t *testing.T) {
		rec := get(h, "/api/cards/42", nil)

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.NotEmpty(t, rec.Header().Get(httpx.RequestIDHeader))
	})

	t.Run("panic", func(t *testing.T) {
		rec := get(h, "/api/decks/panic", &user)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
		require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
	})

	t.Run("unknown prefix", func(t *testing.T) {
		require.Equal(t, http.StatusNotFound, get(h, "/api/mail/1", &user).Code)
	})

	t.Run("health", func(t *testing.T) {
		require.Equal(t, http.StatusNoContent, get(h, "/healthz", nil).Code)
	})
}

func TestHandlerAccessLogNamesRouteAndUser(t *testing.T) {
	var buf bytes.Buffer

	previous := slog.Default()
	slog.SetDefault(logging.New(&buf, logging.Config{}))
	t.Cleanup(func() { slog.SetDefault(previous) })

	var seen uuid.UUID

	user := uuid.New()
	get(mneme.Handler(mneme.Routes{Cards: cardsRoutes(&seen)}), "/api/cards/42", &user)

	var entry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry))
	require.Equal(t, "http request", entry["msg"])
	require.Equal(t, "GET /api/cards/{id}", entry["route"])
	require.Equal(t, user.String(), entry["user_id"])
	require.NotEmpty(t, entry["request_id"])
	require.EqualValues(t, http.StatusNoContent, entry["status"])
}
