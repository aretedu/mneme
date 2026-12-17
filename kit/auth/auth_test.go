package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/auth"
)

const header = "X-User-ID"

func TestUserIDRoundTrip(t *testing.T) {
	id := uuid.New()

	got, ok := auth.UserID(auth.WithUserID(context.Background(), id))

	require.True(t, ok)
	require.Equal(t, id, got)
}

func TestUserIDMissingOrNil(t *testing.T) {
	_, ok := auth.UserID(context.Background())
	require.False(t, ok)

	_, ok = auth.UserID(auth.WithUserID(context.Background(), uuid.Nil()))
	require.False(t, ok)
}

func TestRequireUserID(t *testing.T) {
	_, err := auth.RequireUserID(context.Background())

	require.ErrorContains(t, err, "authentication required")
}

func TestTrustedHeader(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name   string
		value  string
		status int
	}{
		{name: "valid", value: id.String(), status: http.StatusOK},
		{name: "missing", value: "", status: http.StatusUnauthorized},
		{name: "malformed", value: "not-a-uuid", status: http.StatusUnauthorized},
		{name: "nil", value: uuid.Nil().String(), status: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen uuid.UUID
			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				seen, _ = auth.UserID(r.Context())
			})

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
			if tt.value != "" {
				req.Header.Set(header, tt.value)
			}

			rec := httptest.NewRecorder()

			auth.TrustedHeader(header)(next).ServeHTTP(rec, req)

			require.Equal(t, tt.status, rec.Code)

			if tt.status == http.StatusOK {
				require.Equal(t, id, seen)
				return
			}

			require.JSONEq(t, `{"error":"authentication required"}`, rec.Body.String())
			require.Equal(t, uuid.UUID{}, seen)
		})
	}
}

func TestOptionalHeader(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name  string
		value string
		want  uuid.UUID
		found bool
	}{
		{name: "valid", value: id.String(), want: id, found: true},
		{name: "missing", value: ""},
		{name: "malformed", value: "not-a-uuid"},
		{name: "nil", value: uuid.Nil().String()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				seen  uuid.UUID
				found bool
			)

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen, found = auth.UserID(r.Context())
				w.WriteHeader(http.StatusNoContent)
			})

			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody)
			if tt.value != "" {
				req.Header.Set(header, tt.value)
			}

			rec := httptest.NewRecorder()

			auth.OptionalHeader(header)(next).ServeHTTP(rec, req)

			require.Equal(t, http.StatusNoContent, rec.Code)
			require.Equal(t, tt.found, found)
			require.Equal(t, tt.want, seen)
		})
	}
}
