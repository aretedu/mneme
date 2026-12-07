package httpx_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/httpx"
)

var errDomain = errors.New("domain thing missing")

func mapDomain(err error) *httpx.Error {
	if errors.Is(err, errDomain) {
		return httpx.NewError(http.StatusNotFound, "thing not found")
	}

	return nil
}

func serve(fn httpx.HandlerFunc, mapErr httpx.ErrorMapper) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", http.NoBody)
	httpx.Handle(fn, mapErr).ServeHTTP(rec, req)

	return rec
}

func TestHandleSuccess(t *testing.T) {
	rec := serve(func(w http.ResponseWriter, _ *http.Request) error {
		return httpx.WriteJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"ok":"yes"}`, rec.Body.String())
}

func TestHandleErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"http error", httpx.NewError(http.StatusConflict, "conflict"), http.StatusConflict, `{"error":"conflict"}`},
		{"wrapped http error", fmt.Errorf("ctx: %w", httpx.NewError(http.StatusBadRequest, "bad")), http.StatusBadRequest, `{"error":"bad"}`},
		{"mapped error", fmt.Errorf("lookup: %w", errDomain), http.StatusNotFound, `{"error":"thing not found"}`},
		{"unknown error is hidden", errors.New("password=secret"), http.StatusInternalServerError, `{"error":"internal server error"}`},
		{"explicit 500 message is hidden", httpx.NewError(http.StatusInternalServerError, "db password=secret"), http.StatusInternalServerError, `{"error":"internal server error"}`},
		{"non-error status is hidden", httpx.NewError(http.StatusOK, "fine"), http.StatusInternalServerError, `{"error":"internal server error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(func(http.ResponseWriter, *http.Request) error { return tt.err }, mapDomain)

			require.Equal(t, tt.status, rec.Code)
			require.JSONEq(t, tt.body, rec.Body.String())
		})
	}
}

func TestHandleEncodeFailureBecomesInternalError(t *testing.T) {
	rec := serve(func(w http.ResponseWriter, _ *http.Request) error {
		return httpx.WriteJSON(w, http.StatusOK, func() {})
	}, nil)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())
}

func TestErrorUnwrap(t *testing.T) {
	cause := errors.New("cause")
	err := &httpx.Error{Status: http.StatusBadRequest, Message: "bad", Err: cause}

	require.ErrorIs(t, err, cause)
	require.Equal(t, "bad: cause", err.Error())
	require.Equal(t, "bad", httpx.NewError(http.StatusBadRequest, "bad").Error())
}

func TestHandleCanceledRequestIsNotAnError(t *testing.T) {
	logs := captureLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", http.NoBody)

	httpx.Handle(func(http.ResponseWriter, *http.Request) error {
		return fmt.Errorf("select cards: %w", context.Canceled)
	}, nil).ServeHTTP(rec, req)

	require.Equal(t, httpx.StatusClientClosedRequest, rec.Code)
	entry := lastLog(t, logs)
	require.Equal(t, "WARN", entry["level"])
	require.Equal(t, "request canceled by client", entry["msg"])
}

func TestHandleCanceledErrorWithLiveRequestIsInternal(t *testing.T) {
	logs := captureLogs(t)

	rec := serve(func(http.ResponseWriter, *http.Request) error {
		return fmt.Errorf("worker: %w", context.Canceled)
	}, nil)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "ERROR", lastLog(t, logs)["level"])
}
