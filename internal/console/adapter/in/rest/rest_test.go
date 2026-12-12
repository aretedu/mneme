package rest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-admin/internal/console/adapter/in/rest"
	"github.com/aretedu/mneme-admin/internal/console/usecase"
	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/service"
)

type users struct {
	usersv1.AdminServiceClient
}

func (users) ListAccounts(
	context.Context, *usersv1.ListAccountsRequest, ...grpc.CallOption,
) (*usersv1.ListAccountsResponse, error) {
	return &usersv1.ListAccountsResponse{}, nil
}

func (users) GetAccount(
	_ context.Context, req *usersv1.GetAccountRequest, _ ...grpc.CallOption,
) (*usersv1.GetAccountResponse, error) {
	return &usersv1.GetAccountResponse{Account: &usersv1.Account{Id: req.GetUserId(), AgentTokens: 2}}, nil
}

func (users) RevokeAllSessions(
	context.Context, *usersv1.RevokeAllSessionsRequest, ...grpc.CallOption,
) (*usersv1.RevokeAllSessionsResponse, error) {
	return &usersv1.RevokeAllSessionsResponse{Revoked: 3}, nil
}

type billing struct {
	billingv1.AdminServiceClient
}

func (billing) GetBillingAccount(
	context.Context, *billingv1.GetBillingAccountRequest, ...grpc.CallOption,
) (*billingv1.GetBillingAccountResponse, error) {
	return nil, status.Error(codes.Unavailable, "down")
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

	svc := usecase.NewService(usecase.Clients{Users: users{}, Billing: billing{}, Audit: map[string]auditv1.AuditServiceClient{}},
		journal{}, usecase.Settings{})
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

func TestAccountComesAsProtoJSON(t *testing.T) {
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
	assert.Equal(t, "3", body["result"].(map[string]any)["revoked"])
	assert.NotEmpty(t, body["journalId"])
}
