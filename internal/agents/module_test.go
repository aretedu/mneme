package agents_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-users/internal/agents"
	"github.com/aretedu/mneme-users/internal/agents/config"
	"github.com/aretedu/mneme-users/internal/agents/memstore"
)

const origin = "https://mneme.test"

type protected struct {
	mux *http.ServeMux
}

func (p protected) Handle(pattern string, h http.Handler) {
	p.mux.Handle(pattern, auth.TrustedHeader("X-User-ID")(h))
}

func setup(t *testing.T, rateLimit int) http.Handler {
	t.Helper()
	cfg := config.Config{
		DatabaseURL: "x", RequestTTL: 10 * time.Minute, CodeTTL: 2 * time.Minute, AccessTTL: time.Hour, RefreshTTL: 720 * time.Hour,
		TouchEvery: time.Minute, StaleClientsTTL: 168 * time.Hour, MaxPersonal: 20, RateLimit: rateLimit, RateWindow: time.Minute,
		ScopeHeader: "X-Agent-Scope", TokenHeader: "X-Agent-Token",
	}
	require.NoError(t, cfg.Validate())
	counter := 0
	module := agents.NewWith(cfg, memstore.New(), origin+"/", "X-User-ID", time.Now, func() string {
		counter++
		return fmt.Sprintf("SECRET%020d", counter)
	})
	mux := http.NewServeMux()
	module.PublicRoutes(mux)
	module.Routes(protected{mux: mux})

	return mux
}

func send(h http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &v), rec.Body.String())

	return v
}

func TestMetadata(t *testing.T) {
	h := setup(t, 30)

	rec := send(h, http.MethodGet, "/.well-known/oauth-authorization-server", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	meta := decode[map[string]any](t, rec)
	require.Equal(t, origin, meta["issuer"])
	require.Equal(t, origin+"/oauth/token", meta["token_endpoint"])
	require.Equal(t, []any{"S256"}, meta["code_challenge_methods_supported"])
	require.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))

	rec = send(h, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", "", nil)
	resource := decode[map[string]any](t, rec)
	require.Equal(t, origin+"/mcp", resource["resource"])
	require.Equal(t, []any{origin}, resource["authorization_servers"])
}

func TestOAuthOverHTTP(t *testing.T) {
	h := setup(t, 30)
	user := uuid.NewV7()

	rec := send(h, http.MethodPost, "/oauth/register", `{"client_name":"Claude","redirect_uris":["https://claude.ai/cb"],"token_endpoint_auth_method":"none"}`, map[string]string{"Content-Type": "application/json"})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	client := decode[map[string]any](t, rec)
	clientID := client["client_id"].(string)
	require.Equal(t, "none", client["token_endpoint_auth_method"])

	verifier := strings.Repeat("abcdefgh", 6)
	sum := sha256.Sum256([]byte(verifier))
	query := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {"https://claude.ai/cb"}, "state": {"s1"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "scope": {"decks:read decks:write"},
	}
	rec = send(h, http.MethodGet, "/oauth/authorize?"+query.Encode(), "", nil)
	require.Equal(t, http.StatusFound, rec.Code)
	location := rec.Header().Get("Location")
	require.True(t, strings.HasPrefix(location, origin+"/connect/"), location)
	requestID := strings.TrimPrefix(location, origin+"/connect/")

	rec = send(h, http.MethodGet, "/api/users/connect/"+requestID, "", nil)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	asUser := map[string]string{"X-User-ID": user.String(), "Content-Type": "application/json"}
	rec = send(h, http.MethodGet, "/api/users/connect/"+requestID, "", asUser)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "Claude", decode[map[string]any](t, rec)["clientName"])

	rec = send(h, http.MethodPost, "/api/users/connect/"+requestID, `{"approve":true,"scope":"write"}`, asUser)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	redirect, err := url.Parse(decode[map[string]string](t, rec)["redirect"])
	require.NoError(t, err)
	code := redirect.Query().Get("code")
	require.NotEmpty(t, code)

	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {"https://claude.ai/cb"}, "client_id": {clientID}, "code_verifier": {verifier}}
	rec = send(h, http.MethodPost, "/oauth/token", form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	token := decode[map[string]any](t, rec)
	require.Equal(t, "Bearer", token["token_type"])
	require.Equal(t, "decks:read decks:write", token["scope"])

	rec = send(h, http.MethodGet, "/auth/agent", "", map[string]string{"Authorization": "Bearer " + token["access_token"].(string)})
	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, user.String(), rec.Header().Get("X-User-ID"))
	require.Equal(t, "write", rec.Header().Get("X-Agent-Scope"))
	require.NotEmpty(t, rec.Header().Get("X-Agent-Token"))

	rec = send(h, http.MethodPost, "/oauth/token", form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "invalid_grant", decode[map[string]any](t, rec)["error"])
}

func TestAuthorizeErrors(t *testing.T) {
	h := setup(t, 30)

	rec := send(h, http.MethodGet, "/oauth/authorize?client_id=mcp_unknown&redirect_uri=https://evil.example/cb", "", nil)
	require.Equal(t, http.StatusFound, rec.Code)
	require.True(t, strings.HasPrefix(rec.Header().Get("Location"), origin+"/connect?error=invalid_client"))

	rec = send(h, http.MethodPost, "/oauth/register", `{"client_name":"x","redirect_uris":["https://app.example/cb"]}`, map[string]string{"Content-Type": "application/json"})
	clientID := decode[map[string]any](t, rec)["client_id"].(string)
	rec = send(h, http.MethodGet, "/oauth/authorize?response_type=code&state=s&client_id="+clientID+"&redirect_uri=https://app.example/cb", "", nil)
	location, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "app.example", location.Host)
	require.Equal(t, "invalid_request", location.Query().Get("error"))
	require.Equal(t, "s", location.Query().Get("state"))
}

func TestVerifyChallengesUnauthenticatedCalls(t *testing.T) {
	h := setup(t, 30)

	for _, header := range []string{"", "Basic abc", "Bearer mneme_pat_unknown"} {
		rec := send(h, http.MethodGet, "/auth/agent", "", map[string]string{"Authorization": header})
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.Contains(t, rec.Header().Get("WWW-Authenticate"), `resource_metadata="`+origin+`/.well-known/oauth-protected-resource"`)
		require.Empty(t, rec.Header().Get("X-User-ID"))
	}
}

func TestPersonalTokensOverHTTP(t *testing.T) {
	h := setup(t, 30)
	user := uuid.NewV7()
	asUser := map[string]string{"X-User-ID": user.String(), "Content-Type": "application/json"}

	rec := send(h, http.MethodPost, "/api/users/agent-tokens", `{"name":"Claude Code","scope":"read"}`, asUser)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	created := decode[map[string]any](t, rec)
	secret := created["secret"].(string)
	item := created["token"].(map[string]any)
	require.Equal(t, "personal", item["kind"])
	require.NotContains(t, rec.Body.String(), "Hash")

	rec = send(h, http.MethodGet, "/auth/agent", "", map[string]string{"Authorization": "Bearer " + secret})
	require.Equal(t, "read", rec.Header().Get("X-Agent-Scope"))

	rec = send(h, http.MethodGet, "/api/users/agent-tokens", "", asUser)
	list := decode[map[string][]map[string]any](t, rec)["tokens"]
	require.Len(t, list, 1)
	require.NotContains(t, rec.Body.String(), secret)

	rec = send(h, http.MethodPost, "/api/users/agent-tokens", `{"name":"x","scope":"admin"}`, asUser)
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	rec = send(h, http.MethodDelete, "/api/users/agent-tokens/"+item["id"].(string), "", map[string]string{"X-User-ID": uuid.NewV7().String()})
	require.Equal(t, http.StatusNotFound, rec.Code)
	rec = send(h, http.MethodDelete, "/api/users/agent-tokens/"+item["id"].(string), "", asUser)
	require.Equal(t, http.StatusNoContent, rec.Code)
	rec = send(h, http.MethodGet, "/auth/agent", "", map[string]string{"Authorization": "Bearer " + secret})
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestTokenEndpointIsRateLimited(t *testing.T) {
	h := setup(t, 2)
	headers := map[string]string{"Content-Type": "application/x-www-form-urlencoded", "X-Forwarded-For": "203.0.113.9"}

	for range 2 {
		rec := send(h, http.MethodPost, "/oauth/token", "grant_type=password", headers)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}

	rec := send(h, http.MethodPost, "/oauth/token", "grant_type=password", headers)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	headers["X-Forwarded-For"] = "203.0.113.10"
	rec = send(h, http.MethodPost, "/oauth/token", "grant_type=password", headers)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
