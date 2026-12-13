package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/admin/console/adapter/in/rest"
	"github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/service"
)

type users struct {
	usecase.Users
}

func (users) ListAccounts(context.Context, string, int, int) (usecase.AccountList, error) {
	return usecase.AccountList{}, nil
}

func (users) GetAccount(_ context.Context, userID uuid.UUID) (usecase.Account, error) {
	return usecase.Account{ID: userID.String(), AgentTokens: 2}, nil
}

func (users) RevokeAllSessions(context.Context, uuid.UUID) (usecase.Revoked, error) {
	return usecase.Revoked{Revoked: 3}, nil
}

type billing struct {
	usecase.Billing
}

func (billing) Account(context.Context, uuid.UUID) (usecase.BillingAccount, error) {
	return usecase.BillingAccount{}, errors.New("down")
}

type journal struct{}

func (journal) Begin(context.Context, usecase.JournalEntry) (uuid.UUID, error) {
	return uuid.NewV7(), nil
}
func (journal) Finish(context.Context, uuid.UUID, error)           {}
func (journal) View(context.Context, uuid.UUID, uuid.UUID, string) {}
func (journal) Actions(context.Context, uuid.UUID) ([]usecase.JournalEntry, error) {
	return nil, nil
}

func (journal) Views(context.Context, uuid.UUID) ([]usecase.JournalView, error) {
	return nil, nil
}

func server(t *testing.T) *httptest.Server {
	t.Helper()

	svc := usecase.NewService(usecase.Sources{Users: users{}, Billing: billing{}, Events: map[string]usecase.Events{}},
		journal{})
	mux := http.NewServeMux()
	rest.NewHandler(svc).Routes(service.Router{Mux: mux, Middleware: func(next http.Handler) http.Handler {
		return auth.TrustedHeader("X-User-ID")(auth.TrustedRole("X-User-Role")(next))
	}})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func send(t *testing.T, srv *httptest.Server, method, path, role, body string) (int, map[string]any) {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), method, srv.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("X-User-ID", uuid.NewV7().String())
	req.Header.Set("X-User-Role", role)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)

	return resp.StatusCode, out
}

func TestNonAdminsAreForbidden(t *testing.T) {
	srv := server(t)

	code, _ := send(t, srv, http.MethodGet, "/api/admin/users", "user", "")
	assert.Equal(t, http.StatusForbidden, code)
}

func TestUnavailablePartIsReported(t *testing.T) {
	srv := server(t)
	id := uuid.NewV7().String()

	code, body := send(t, srv, http.MethodGet, "/api/admin/users/"+id+"/billing", "admin", "")
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, []any{"billing"}, body["unavailable"])
}

func TestActionNeedsReason(t *testing.T) {
	srv := server(t)
	path := "/api/admin/users/" + uuid.NewV7().String() + "/actions/revoke_sessions"

	code, _ := send(t, srv, http.MethodPost, path, "admin", `{}`)
	assert.Equal(t, http.StatusBadRequest, code)

	code, body := send(t, srv, http.MethodPost, path, "admin", `{"reason":"втрачений телефон"}`)
	require.Equal(t, http.StatusOK, code)
	assert.InDelta(t, 3, body["result"].(map[string]any)["revoked"], 0)
	assert.NotEmpty(t, body["journalId"])
}
