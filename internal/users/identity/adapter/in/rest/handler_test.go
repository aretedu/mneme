package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/identity/adapter/in/rest"
	"github.com/aretedu/mneme/internal/users/identity/domain"
	"github.com/aretedu/mneme/internal/users/identity/usecase"
)

var (
	testUser    = uuid.New()
	testExpires = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
)

type fakeSessions struct {
	beginReturnTo string
	beginErr      error
	complete      usecase.Completed
	completeErr   error
	authToken     string
	authErr       error
	role          string
	loggedOut     string
}

func (f *fakeSessions) Begin(_ context.Context, returnTo string) (string, error) {
	f.beginReturnTo = returnTo
	return "https://accounts.example/auth?state=s", f.beginErr
}

func (f *fakeSessions) Complete(context.Context, string, string) (usecase.Completed, error) {
	return f.complete, f.completeErr
}

func (f *fakeSessions) Authenticate(_ context.Context, token string) (uuid.UUID, time.Time, error) {
	f.authToken = token
	if f.authErr != nil {
		return uuid.UUID{}, time.Time{}, f.authErr
	}

	if token == "" {
		return uuid.UUID{}, time.Time{}, domain.ErrUnauthenticated
	}

	return testUser, testExpires, nil
}

func (f *fakeSessions) Authorize(ctx context.Context, token string) (usecase.Principal, error) {
	userID, expires, err := f.Authenticate(ctx, token)
	if err != nil {
		return usecase.Principal{}, err
	}

	role := f.role
	if role == "" {
		role = "user"
	}

	return usecase.Principal{UserID: userID, Role: role, ExpiresAt: expires}, nil
}

func (f *fakeSessions) Logout(_ context.Context, token string) error {
	f.loggedOut = token
	return nil
}

func serve(t *testing.T, f *fakeSessions, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	rest.NewHandler(f, rest.Options{
		Provider:     "google",
		PublicOrigin: "http://localhost:5173/",
		CookieName:   "mneme_session",
		CookieSecure: true,
		UserHeader:   "X-User-ID",
		RoleHeader:   "X-User-Role",
	}).Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func withCookie(req *http.Request, value string) *http.Request {
	req.AddCookie(&http.Cookie{Name: "mneme_session", Value: value})
	return req
}

func TestLoginRedirectsToProvider(t *testing.T) {
	f := &fakeSessions{}

	rec := serve(t, f, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google/login?return_to=/decks", http.NoBody))

	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "https://accounts.example/auth?state=s", rec.Header().Get("Location"))
	require.Equal(t, "/decks", f.beginReturnTo)
}

func TestLoginFailureIsInternalError(t *testing.T) {
	rec := serve(t, &fakeSessions{beginErr: errors.New("discovery down")}, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google/login", http.NoBody))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestCallbackSetsCookieAndReturns(t *testing.T) {
	f := &fakeSessions{complete: usecase.Completed{Token: "tok", UserID: testUser, ExpiresAt: testExpires, ReturnTo: "/decks"}}

	rec := serve(t, f, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google/callback?state=s&code=c", http.NoBody))

	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "http://localhost:5173/decks", rec.Header().Get("Location"))
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	c := cookies[0]
	require.Equal(t, "mneme_session", c.Name)
	require.Equal(t, "tok", c.Value)
	require.True(t, c.HttpOnly)
	require.True(t, c.Secure)
	require.Equal(t, http.SameSiteLaxMode, c.SameSite)
	require.Equal(t, "/", c.Path)
	require.True(t, testExpires.Equal(c.Expires))
}

func TestCallbackFailuresRedirectWithReason(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		err    error
		reason string
	}{
		{"user cancelled", "?error=access_denied", nil, "cancelled"},
		{"expired", "?state=s&code=c", domain.ErrLoginExpired, "expired"},
		{"rejected", "?state=s&code=c", errors.Join(domain.ErrLoginRejected, errors.New("bad token")), "rejected"},
		{"failed", "?state=s&code=c", errors.New("db down"), "failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, &fakeSessions{completeErr: tt.err}, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/google/callback"+tt.query, http.NoBody))

			require.Equal(t, http.StatusFound, rec.Code)
			require.Equal(t, "http://localhost:5173/?auth_error="+tt.reason, rec.Header().Get("Location"))
			require.Empty(t, rec.Result().Cookies())
		})
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	f := &fakeSessions{}

	rec := serve(t, f, withCookie(httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/auth/logout", http.NoBody), "tok"))

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "tok", f.loggedOut)
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, -1, cookies[0].MaxAge)
}

func TestStatus(t *testing.T) {
	t.Run("signed in refreshes cookie", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, withCookie(httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/status", http.NoBody), "tok"))

		require.Equal(t, http.StatusOK, rec.Code)
		require.JSONEq(t, `{"authenticated":true,"userId":"`+testUser.String()+`","expiresAt":"2026-12-11T12:00:00Z"}`, rec.Body.String())
		require.Equal(t, "tok", rec.Result().Cookies()[0].Value)
	})

	t.Run("anonymous", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/status", http.NoBody))

		require.Equal(t, http.StatusOK, rec.Code)
		require.JSONEq(t, `{"authenticated":false}`, rec.Body.String())
		require.Empty(t, rec.Result().Cookies())
	})

	t.Run("stale cookie is cleared", func(t *testing.T) {
		rec := serve(t, &fakeSessions{authErr: domain.ErrUnauthenticated}, withCookie(httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/status", http.NoBody), "old"))

		require.JSONEq(t, `{"authenticated":false}`, rec.Body.String())
		require.Equal(t, -1, rec.Result().Cookies()[0].MaxAge)
	})
}

func TestSessionForwardAuth(t *testing.T) {
	forwarded := func(method, origin string) *http.Request {
		req := withCookie(httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/session", http.NoBody), "tok")
		req.Header.Set("X-Forwarded-Method", method)

		if origin != "" {
			req.Header.Set("Origin", origin)
		}

		return req
	}

	t.Run("valid session passes the user id", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, forwarded(http.MethodPost, "http://localhost:5173"))

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, testUser.String(), rec.Header().Get("X-User-ID"))
		require.Equal(t, "user", rec.Header().Get("X-User-Role"))
	})

	t.Run("no session", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/session", http.NoBody))

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.Empty(t, rec.Header().Get("X-User-ID"))
	})

	t.Run("cross-site write is refused", func(t *testing.T) {
		f := &fakeSessions{}

		rec := serve(t, f, forwarded(http.MethodDelete, "https://evil.example"))

		require.Equal(t, http.StatusForbidden, rec.Code)
		require.Empty(t, f.authToken)
	})

	t.Run("cross-site read is allowed through to the session check", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, forwarded(http.MethodGet, "https://evil.example"))

		require.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("storage failure is not a 401", func(t *testing.T) {
		rec := serve(t, &fakeSessions{authErr: errors.New("db down")}, forwarded(http.MethodGet, ""))

		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestAdminForwardAuth(t *testing.T) {
	request := func() *http.Request {
		return withCookie(httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/admin", http.NoBody), "tok")
	}

	t.Run("admin passes with role", func(t *testing.T) {
		rec := serve(t, &fakeSessions{role: "admin"}, request())

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, testUser.String(), rec.Header().Get("X-User-ID"))
		require.Equal(t, "admin", rec.Header().Get("X-User-Role"))
	})

	t.Run("ordinary user is forbidden", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, request())

		require.Equal(t, http.StatusForbidden, rec.Code)
		require.Empty(t, rec.Header().Get("X-User-ID"))
	})

	t.Run("no session", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/admin", http.NoBody))

		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestVisitorForwardAuth(t *testing.T) {
	request := func(method, origin string, cookie bool) *http.Request {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/auth/visitor", http.NoBody)
		req.Header.Set("X-Forwarded-Method", method)

		if origin != "" {
			req.Header.Set("Origin", origin)
		}

		if cookie {
			return withCookie(req, "tok")
		}

		return req
	}

	t.Run("signed in passes the user", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, request(http.MethodPost, "http://localhost:5173", true))

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, testUser.String(), rec.Header().Get("X-User-ID"))
	})

	t.Run("guest passes without a user", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, request(http.MethodPost, "", false))

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Header().Get("X-User-ID"))
	})

	t.Run("broken session store still passes as a guest", func(t *testing.T) {
		rec := serve(t, &fakeSessions{authErr: errors.New("db down")}, request(http.MethodPost, "", true))

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Header().Get("X-User-ID"))
	})

	t.Run("foreign origin is refused", func(t *testing.T) {
		rec := serve(t, &fakeSessions{}, request(http.MethodPost, "https://evil.example", false))

		require.Equal(t, http.StatusForbidden, rec.Code)
	})
}
