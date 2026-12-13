package rest_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-users/internal/accounts/adapter/in/rest"
	"github.com/aretedu/mneme-users/internal/accounts/config"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
	"github.com/aretedu/mneme-users/internal/accounts/usecase/mocks"
)

var (
	testUser = uuid.New()
	created  = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
)

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockAccounts) {
	t.Helper()
	accounts := mocks.NewMockAccounts(t)
	mux := http.NewServeMux()
	rest.NewHandler(accounts, config.Config{MaxBodyBytes: 1024, DatabaseURL: "postgres://unused"}).Routes(mux)

	return mux, accounts
}

func do(mux http.Handler, method, body string, user bool) *httptest.ResponseRecorder {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequestWithContext(context.Background(), method, "/api/users/me", http.NoBody)
	} else {
		req = httptest.NewRequestWithContext(context.Background(), method, "/api/users/me", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}

	if user {
		req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func user() domain.User {
	return domain.User{ID: testUser, DisplayName: "Ada", AvatarURL: "https://x/a.png", CreatedAt: created, UpdatedAt: created, Role: domain.RoleAdmin}
}

func TestMe(t *testing.T) {
	mux, accounts := newMux(t)
	accounts.EXPECT().Get(mock.Anything, testUser).Return(user(), nil).Once()

	rec := do(mux, http.MethodGet, "", true)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, fmt.Sprintf(`{"id":%q,"displayName":"Ada","avatarUrl":"https://x/a.png","createdAt":"2026-11-11T12:00:00Z","role":"admin"}`, testUser), rec.Body.String())
}

func TestRename(t *testing.T) {
	mux, accounts := newMux(t)
	renamed := user()
	renamed.DisplayName = "Countess"
	accounts.EXPECT().Rename(mock.Anything, testUser, "Countess").Return(renamed, nil).Once()

	rec := do(mux, http.MethodPatch, `{"displayName":"Countess"}`, true)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"displayName":"Countess"`)
}

func TestDelete(t *testing.T) {
	mux, accounts := newMux(t)
	accounts.EXPECT().Delete(mock.Anything, testUser).Return(nil).Once()

	rec := do(mux, http.MethodDelete, "", true)

	require.Equal(t, http.StatusNoContent, rec.Code)
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{"not found", domain.ErrNotFound, http.StatusNotFound},
		{"invalid", &domain.ValidationError{Message: "display name is required"}, http.StatusUnprocessableEntity},
		{"internal", errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux, accounts := newMux(t)
			accounts.EXPECT().Rename(mock.Anything, testUser, "x").Return(domain.User{}, tt.err).Once()

			rec := do(mux, http.MethodPatch, `{"displayName":"x"}`, true)

			require.Equal(t, tt.status, rec.Code)
		})
	}
}

func TestRequiresUser(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
		mux, _ := newMux(t)

		rec := do(mux, method, `{"displayName":"x"}`, false)

		require.Equal(t, http.StatusUnauthorized, rec.Code, method)
	}
}
