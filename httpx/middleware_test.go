package httpx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(logging.New(&buf, logging.Config{Level: slog.LevelDebug}))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return &buf
}

func lastLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")

	var entry map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[len(lines)-1]), &entry))

	return entry
}

func TestChainOrder(t *testing.T) {
	var order []string
	mark := func(name string) httpx.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := httpx.Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "handler") }), mark("a"), mark("b"))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.Equal(t, []string{"a", "b", "handler"}, order)
}

func TestRequestIDGeneratesAndPropagates(t *testing.T) {
	logs := captureLogs(t)
	h := httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "inside")
	}))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	id := rec.Header().Get(httpx.RequestIDHeader)
	require.NotEmpty(t, id)
	require.Equal(t, id, lastLog(t, logs)["request_id"])
}

func TestRequestIDKeepsValidIncomingValue(t *testing.T) {
	h := httpx.RequestID(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	req.Header.Set(httpx.RequestIDHeader, "abc-123_x.y")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, "abc-123_x.y", rec.Header().Get(httpx.RequestIDHeader))
}

func TestRequestIDReplacesUnsafeIncomingValue(t *testing.T) {
	for _, raw := range []string{"bad id", "a\"b", strings.Repeat("a", 65), "<script>"} {
		t.Run(raw, func(t *testing.T) {
			h := httpx.RequestID(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
			req.Header.Set(httpx.RequestIDHeader, raw)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			got := rec.Header().Get(httpx.RequestIDHeader)
			require.NotEmpty(t, got)
			require.NotEqual(t, raw, got)
		})
	}
}

func TestSecureHeaders(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.SecureHeaders(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.NotEmpty(t, rec.Header().Get("Content-Security-Policy"))
}

func TestAccessLogRecordsStatusAndRoute(t *testing.T) {
	logs := captureLogs(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("hey"))
	})
	copyRequest := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), copyKey{}, 1)))
		})
	}
	h := httpx.Chain(httpx.Routes(mux), httpx.AccessLog, copyRequest)

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items/1", http.NoBody))

	entry := lastLog(t, logs)
	require.Equal(t, "http request", entry["msg"])
	require.EqualValues(t, http.StatusTeapot, entry["status"])
	require.EqualValues(t, 3, entry["bytes"])
	require.Equal(t, "GET /items/{id}", entry["route"])
	require.Equal(t, "/items/1", entry["path"])
	require.IsType(t, float64(0), entry["duration_ms"])
	require.NotContains(t, entry, "duration")
}

func TestAccessLogIncludesAnnotationsFromInnerHandlers(t *testing.T) {
	logs := captureLogs(t)
	inner := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		logging.Annotate(r.Context(), slog.String("user_id", "u1"))
	})

	httpx.AccessLog(inner).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.Equal(t, "u1", lastLog(t, logs)["user_id"])
}

func TestRoutesSkipsUnknownPaths(t *testing.T) {
	logs := captureLogs(t)
	h := httpx.AccessLog(httpx.Routes(http.NewServeMux()))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nope", http.NoBody))

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.NotContains(t, lastLog(t, logs), "route")
}

func TestAccessLogDefaultsToOK(t *testing.T) {
	logs := captureLogs(t)

	httpx.AccessLog(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.EqualValues(t, http.StatusOK, lastLog(t, logs)["status"])
}

func TestRecoverTurnsPanicIntoInternalError(t *testing.T) {
	logs := captureLogs(t)
	rec := httptest.NewRecorder()

	httpx.Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })).
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
	entry := lastLog(t, logs)
	require.Equal(t, "panic recovered", entry["msg"])
	require.Equal(t, "boom", entry["panic"])
}

func TestRecoverDoesNotRewriteStartedResponse(t *testing.T) {
	captureLogs(t)
	rec := httptest.NewRecorder()

	httpx.Recover(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		panic("late")
	})).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.Equal(t, http.StatusAccepted, rec.Code)
	require.Empty(t, rec.Body.String())
}

func TestRecoverRepanicsOnAbortHandler(t *testing.T) {
	h := httpx.Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))

	require.PanicsWithValue(t, http.ErrAbortHandler, func() {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))
	})
}

func TestRecorderSupportsResponseController(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.AccessLog(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		require.NoError(t, http.NewResponseController(w).Flush())
	})).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	require.True(t, rec.Flushed)
}

type copyKey struct{}
