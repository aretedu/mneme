package httpx_test

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/httpx"
)

type payload struct {
	Name string `json:"name"`
}

func jsonRequest(contentType, body string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return req
}

func TestDecodeJSON(t *testing.T) {
	got, err := httpx.DecodeJSON[payload](httptest.NewRecorder(), jsonRequest("application/json; charset=utf-8", `{"name":"x"}`), 1024)

	require.NoError(t, err)
	require.Equal(t, payload{Name: "x"}, got)
}

func TestDecodeJSONRejectsBadRequests(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		status      int
		message     string
	}{
		{"missing content type", "", `{"name":"x"}`, http.StatusUnsupportedMediaType, "content type must be application/json"},
		{"wrong content type", "text/plain", `{"name":"x"}`, http.StatusUnsupportedMediaType, "content type must be application/json"},
		{"malformed content type", "application/json; =", `{"name":"x"}`, http.StatusUnsupportedMediaType, "content type must be application/json"},
		{"empty body", "application/json", "", http.StatusBadRequest, "request body is required"},
		{"whitespace body", "application/json", "   ", http.StatusBadRequest, "request body is required"},
		{"malformed", "application/json", `{"name":`, http.StatusBadRequest, "invalid JSON body"},
		{"unknown field", "application/json", `{"name":"x","extra":1}`, http.StatusBadRequest, "invalid JSON body"},
		{"wrong type", "application/json", `{"name":1}`, http.StatusBadRequest, "invalid JSON body"},
		{"array", "application/json", `[]`, http.StatusBadRequest, "invalid JSON body"},
		{"trailing object", "application/json", `{"name":"x"}{}`, http.StatusBadRequest, "body must contain a single JSON object"},
		{"trailing garbage", "application/json", `{"name":"x"} x`, http.StatusBadRequest, "body must contain a single JSON object"},
		{"too large", "application/json", `{"name":"` + strings.Repeat("x", 64) + `"}`, http.StatusRequestEntityTooLarge, "request body is too large"},
		{"too large trailing", "application/json", `{"name":"x"}` + strings.Repeat(" ", 64), http.StatusRequestEntityTooLarge, "request body is too large"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := httpx.DecodeJSON[payload](httptest.NewRecorder(), jsonRequest(tt.contentType, tt.body), 32)

			httpErr, ok := errors.AsType[*httpx.Error](err)
			require.True(t, ok, "error %v is not *httpx.Error", err)
			require.Equal(t, tt.status, httpErr.Status)
			require.Equal(t, tt.message, httpErr.Message)
			require.Equal(t, payload{}, got)
		})
	}
}

func TestDecodeJSONRejectsNonPositiveLimit(t *testing.T) {
	_, err := httpx.DecodeJSON[payload](httptest.NewRecorder(), jsonRequest("application/json", `{}`), 0)

	require.Error(t, err)
	_, ok := errors.AsType[*httpx.Error](err)
	require.False(t, ok)
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()

	require.NoError(t, httpx.WriteJSON(rec, http.StatusCreated, payload{Name: "x"}))

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.JSONEq(t, `{"name":"x"}`, rec.Body.String())
}

func TestWriteJSONEncodeFailureWritesNothing(t *testing.T) {
	rec := httptest.NewRecorder()

	err := httpx.WriteJSON(rec, http.StatusOK, math.NaN())

	require.Error(t, err)
	require.False(t, rec.Flushed)
	require.Empty(t, rec.Body.String())
	require.Empty(t, rec.Header().Get("Content-Type"))
}

func TestNoContent(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.NoContent(rec)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Empty(t, rec.Body.String())
}
