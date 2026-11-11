package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/dev/mneme/internal/platform/httpx"
)

func pathUUID(t *testing.T, raw string) (uuid.UUID, bool) {
	t.Helper()

	var (
		id uuid.UUID
		ok bool
	)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(_ http.ResponseWriter, r *http.Request) {
		id, ok = httpx.PathUUID(r, "id")
	})
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/items/"+raw, nil))
	return id, ok
}

func TestPathUUID(t *testing.T) {
	want := uuid.New()

	got, ok := pathUUID(t, want.String())

	require.True(t, ok)
	require.Equal(t, want, got)
}

func TestPathUUIDRejectsInvalid(t *testing.T) {
	for _, raw := range []string{"not-a-uuid", uuid.Nil().String(), "123"} {
		t.Run(raw, func(t *testing.T) {
			_, ok := pathUUID(t, raw)

			require.False(t, ok)
		})
	}
}
