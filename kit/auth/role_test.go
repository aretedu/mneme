package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/auth"
)

func roleOf(t *testing.T, value string) (string, int) {
	t.Helper()

	var got string

	handler := auth.TrustedRole("X-User-Role")(auth.RequireAdmin(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = auth.Role(r.Context())
	})))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	if value != "" {
		req.Header.Set("X-User-Role", value)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return got, rec.Code
}

func TestRequireAdminLetsAdminsThrough(t *testing.T) {
	role, code := roleOf(t, "admin")

	require.Equal(t, http.StatusOK, code)
	require.Equal(t, auth.RoleAdmin, role)
}

func TestRequireAdminRefusesOthers(t *testing.T) {
	for _, value := range []string{"", "user", "Admin", "root"} {
		_, code := roleOf(t, value)
		require.Equal(t, http.StatusForbidden, code, value)
	}
}
