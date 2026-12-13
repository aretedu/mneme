package app_test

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

	"github.com/aretedu/mneme-cards/internal/app"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
)

func TestNewRejectsInvalidConfigBeforeConnecting(t *testing.T) {
	a, err := app.New(context.Background(), app.Config{})

	require.ErrorContains(t, err, "database url is required")
	require.Nil(t, a)
}

func TestNewReportsDatabaseConnectionError(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"MNEME_CARDS_DATABASE_URL":   "postgres://%zz",
		"MNEME_DECKS_DATABASE_URL":   "postgres://%zz",
		"MNEME_PLUGINS_DATABASE_URL": "postgres://%zz",
		"MNEME_REVIEW_DATABASE_URL":  "postgres://%zz",
		"MNEME_AUDIT_DATABASE_URL":   "postgres://%zz",
		"MNEME_DRIVE_GRPC_TARGET":    "drive:9090",
		"MNEME_USERS_GRPC_TARGET":    "users:9090",
	})
	require.NoError(t, err)

	a, err := app.New(context.Background(), cfg)

	require.ErrorContains(t, err, "connect decks database")
	require.Nil(t, a)
}

func TestHandlerAppliesMiddleware(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"MNEME_CARDS_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_DECKS_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_PLUGINS_DATABASE_URL": "postgres://localhost/mneme",
		"MNEME_REVIEW_DATABASE_URL":  "postgres://localhost/mneme",
		"MNEME_AUDIT_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_DRIVE_GRPC_TARGET":    "drive:9090",
		"MNEME_USERS_GRPC_TARGET":    "users:9090",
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
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/whoami", http.NoBody)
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

		h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/whoami", http.NoBody))

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.NotEmpty(t, rec.Header().Get(httpx.RequestIDHeader))
	})

	t.Run("panic", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/panic", http.NoBody)
		req.Header.Set("X-User-ID", user.String())
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
		require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
	})
}

func TestHandlerAccessLogNamesRouteAndUser(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(logging.New(&buf, logging.Config{}))
	t.Cleanup(func() { slog.SetDefault(previous) })
	cfg, err := app.LoadConfig(map[string]string{
		"MNEME_CARDS_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_DECKS_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_PLUGINS_DATABASE_URL": "postgres://localhost/mneme",
		"MNEME_REVIEW_DATABASE_URL":  "postgres://localhost/mneme",
		"MNEME_AUDIT_DATABASE_URL":   "postgres://localhost/mneme",
		"MNEME_DRIVE_GRPC_TARGET":    "drive:9090",
		"MNEME_USERS_GRPC_TARGET":    "users:9090",
	})
	require.NoError(t, err)
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/things/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	user := uuid.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/things/42", http.NoBody)
	req.Header.Set("X-User-ID", user.String())

	app.Handler(cfg, routes).ServeHTTP(httptest.NewRecorder(), req)

	var entry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry))
	require.Equal(t, "http request", entry["msg"])
	require.Equal(t, "GET /api/things/{id}", entry["route"])
	require.Equal(t, user.String(), entry["user_id"])
	require.NotEmpty(t, entry["request_id"])
	require.EqualValues(t, http.StatusNoContent, entry["status"])
}
