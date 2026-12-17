package rest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/admin/visits/adapter/in/rest"
	"github.com/aretedu/mneme/internal/admin/visits/domain"
	"github.com/aretedu/mneme/internal/admin/visits/usecase"
	"github.com/aretedu/mneme/kit/auth"
)

const (
	userHeader = "X-User-ID"
	roleHeader = "X-User-Role"
	origin     = "https://mneme.test"
)

type memRepo struct {
	mu       sync.Mutex
	views    []domain.View
	visitors map[uuid.UUID]domain.Visitor
}

func newMemRepo() *memRepo {
	return &memRepo{visitors: map[uuid.UUID]domain.Visitor{}}
}

func (m *memRepo) Record(_ context.Context, v domain.View) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.views = append(m.views, v)

	visitor, ok := m.visitors[v.VisitorID]
	if !ok {
		visitor = domain.Visitor{ID: v.VisitorID, FirstSeenAt: v.At}
	}

	if v.UserID != nil {
		visitor.UserID = v.UserID
	}

	visitor.LastSeenAt, visitor.IP, visitor.Country, visitor.UserAgent = v.At, v.IP, v.Country, v.UserAgent
	visitor.Bot = visitor.Bot || v.Bot
	visitor.Views++
	m.visitors[v.VisitorID] = visitor

	return nil
}

func (m *memRepo) Visitor(_ context.Context, id uuid.UUID) (domain.Visitor, error) {
	v, ok := m.visitors[id]
	if !ok {
		return domain.Visitor{}, domain.ErrNotFound
	}

	return v, nil
}

func (m *memRepo) Visitors(_ context.Context, f domain.Filter) ([]domain.Visitor, error) {
	out := []domain.Visitor{}

	for _, v := range m.visitors {
		if f.Kind == domain.KindUsers && v.UserID == nil {
			continue
		}

		out = append(out, v)
	}

	return out[:min(len(out), f.Limit)], nil
}

func (m *memRepo) UserVisitors(_ context.Context, userID uuid.UUID, _ int) ([]domain.Visitor, error) {
	out := []domain.Visitor{}

	for _, v := range m.visitors {
		if v.UserID != nil && *v.UserID == userID {
			out = append(out, v)
		}
	}

	return out, nil
}

func (m *memRepo) Views(_ context.Context, ids []uuid.UUID, _ time.Time, _ int) ([]domain.View, error) {
	out := []domain.View{}

	for _, v := range m.views {
		if slices.Contains(ids, v.VisitorID) {
			out = append(out, v)
		}
	}

	return out, nil
}

func (m *memRepo) Summary(context.Context, time.Time, string, int) (domain.Summary, error) {
	return domain.Summary{Visitors: len(m.visitors), Views: len(m.views)}, nil
}

func (m *memRepo) DeleteUser(context.Context, uuid.UUID) (int, error) { return 0, nil }

func (m *memRepo) Purge(context.Context, time.Time) (int, error) { return 0, nil }

type names map[uuid.UUID]string

func (n names) Names(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		out[id] = n[id]
	}

	return out, nil
}

func setup(t *testing.T, limit int, people names) (*memRepo, http.Handler) {
	t.Helper()

	repo := newMemRepo()
	now := func() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) }
	h := rest.NewHandler(usecase.NewService(repo, people, origin, now), rest.Options{
		CookieName: "mneme_visitor", CookieMaxAge: time.Hour, CookieSecure: true, ClientIPHeader: "X-Client-IP",
		CountryHeader: "CF-IPCountry", RateLimit: limit, RateWindow: time.Minute,
	}, now)

	mux := http.NewServeMux()
	h.PublicRoutes(mux)

	admin := http.NewServeMux()
	h.AdminRoutes(admin)
	mux.Handle("/api/admin/", auth.TrustedRole(roleHeader)(auth.TrustedHeader(userHeader)(admin)))

	return repo, auth.OptionalHeader(userHeader)(mux)
}

func beacon(body string, headers map[string]string) *http.Request {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/visits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Firefox/140.0")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return req
}

func TestBeaconCreatesVisitorAndReusesCookie(t *testing.T) {
	repo, h := setup(t, 10, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/registry?q=x","referrer":"https://www.google.com/search?q=mneme"}`,
		map[string]string{"X-Client-IP": "203.0.113.7", "CF-IPCountry": "ua"}))
	require.Equal(t, http.StatusNoContent, rec.Code)

	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, "mneme_visitor", cookies[0].Name)
	assert.True(t, cookies[0].HttpOnly)
	assert.True(t, cookies[0].Secure)

	require.Len(t, repo.views, 1)
	first := repo.views[0]
	assert.Equal(t, "/registry", first.Path)
	assert.Equal(t, "https://www.google.com/search", first.Referrer)
	assert.Equal(t, "203.0.113.7", first.IP)
	assert.Equal(t, "UA", first.Country)
	assert.Nil(t, first.UserID)
	assert.False(t, first.Bot)
	assert.Equal(t, cookies[0].Value, first.VisitorID.String())

	user := uuid.NewV7()
	req := beacon(`{"path":"/decks"}`, map[string]string{"X-Client-IP": "203.0.113.7", userHeader: user.String()})
	req.AddCookie(cookies[0])

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Result().Cookies())

	require.Len(t, repo.views, 2)
	assert.Equal(t, first.VisitorID, repo.views[1].VisitorID)
	require.NotNil(t, repo.views[1].UserID)
	assert.Equal(t, user, *repo.views[1].UserID)
	assert.Equal(t, user, *repo.visitors[first.VisitorID].UserID)
}

func TestBeaconMarksAutomatedAndIgnoresBadPaths(t *testing.T) {
	repo, h := setup(t, 10, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"https://evil.example/"}`, nil))
	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, repo.views)
	assert.Empty(t, rec.Result().Cookies())

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/","automated":true}`, nil))
	require.Len(t, repo.views, 1)
	assert.True(t, repo.views[0].Bot)
}

func TestBeaconRejectsUnknownFieldsAndLargeBodies(t *testing.T) {
	repo, h := setup(t, 10, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/","ip":"1.2.3.4"}`, nil))
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/`+strings.Repeat("a", 4096)+`"}`, nil))
	assert.NotEqual(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, repo.views)
}

func TestBeaconRateLimitPerIP(t *testing.T) {
	repo, h := setup(t, 2, nil)

	for range 4 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, beacon(`{"path":"/"}`, map[string]string{"X-Client-IP": "198.51.100.1"}))
		require.Equal(t, http.StatusNoContent, rec.Code)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/"}`, map[string]string{"X-Client-IP": "198.51.100.2"}))

	assert.Len(t, repo.views, 3)
}

func adminGet(path, role string) *http.Request {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, http.NoBody)
	req.Header.Set(userHeader, uuid.NewV7().String())
	req.Header.Set(roleHeader, role)

	return req
}

func TestAdminRoutesNeedAdmin(t *testing.T) {
	_, h := setup(t, 10, nil)

	for _, path := range []string{"/api/admin/visits/summary", "/api/admin/visitors", "/api/admin/users/" + uuid.NewV7().String() + "/visits"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, adminGet(path, "user"))
		assert.Equal(t, http.StatusForbidden, rec.Code, path)
	}
}

func TestAdminVisitorsWithNames(t *testing.T) {
	user := uuid.NewV7()
	_, h := setup(t, 10, names{user: "Олена"})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, beacon(`{"path":"/"}`, map[string]string{userHeader: user.String()}))
	require.Equal(t, http.StatusNoContent, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, adminGet("/api/admin/visitors?kind=users", "admin"))
	require.Equal(t, http.StatusOK, rec.Code)

	var page struct {
		Visitors []struct {
			ID       uuid.UUID `json:"id"`
			UserName string    `json:"userName"`
			Views    int       `json:"views"`
		} `json:"visitors"`
		Next any `json:"next"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
	require.Len(t, page.Visitors, 1)
	assert.Equal(t, "Олена", page.Visitors[0].UserName)
	assert.Nil(t, page.Next)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, adminGet("/api/admin/visitors/"+page.Visitors[0].ID.String(), "admin"))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"userName":"Олена"`)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, adminGet("/api/admin/visitors/"+uuid.NewV7().String(), "admin"))
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, adminGet("/api/admin/visitors?kind=admins", "admin"))
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, adminGet("/api/admin/users/"+user.String()+"/visits", "admin"))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"path":"/"`)
}

func TestAdminSummaryTimezone(t *testing.T) {
	_, h := setup(t, 10, nil)

	req := adminGet("/api/admin/visits/summary?days=7", "admin")
	req.Header.Set("X-Timezone", "Europe/Kyiv")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"days":7`)

	req = adminGet("/api/admin/visits/summary", "admin")
	req.Header.Set("X-Timezone", "Mars/Olympus")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
