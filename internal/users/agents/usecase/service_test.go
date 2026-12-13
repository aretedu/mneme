package usecase_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/agents/domain"
	"github.com/aretedu/mneme/internal/users/agents/memstore"
	"github.com/aretedu/mneme/internal/users/agents/usecase"
)

const issuer = "https://mneme.test"

var (
	user     = uuid.NewV7()
	verifier = strings.Repeat("verifier-", 6)
)

func challenge(v string) string {
	sum := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type fixture struct {
	svc  *usecase.Service
	repo *memstore.Store
	now  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{repo: memstore.New(), now: time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)}
	counter := 0
	f.svc = usecase.NewService(f.repo, func() time.Time { return f.now }, func() string {
		counter++
		return fmt.Sprintf("SECRET%020d", counter)
	}, usecase.Settings{
		Issuer:          issuer,
		Resource:        issuer + "/mcp",
		RequestTTL:      10 * time.Minute,
		CodeTTL:         2 * time.Minute,
		AccessTTL:       time.Hour,
		RefreshTTL:      30 * 24 * time.Hour,
		TouchEvery:      time.Minute,
		StaleClientsTTL: 7 * 24 * time.Hour,
		MaxPersonal:     2,
	})

	return f
}

func (f *fixture) client(ctx context.Context, t *testing.T) domain.Client {
	t.Helper()
	client, err := f.svc.Register(ctx, "Claude", []string{"https://claude.ai/cb", "http://localhost:3000/callback"})
	require.NoError(t, err)

	return client
}

func (f *fixture) authorize(ctx context.Context, t *testing.T, client domain.Client, scope string) string {
	t.Helper()
	id, err := f.svc.Authorize(ctx, usecase.AuthorizeParams{
		ResponseType: "code", ClientID: client.ID, RedirectURI: "https://claude.ai/cb", State: "xyz",
		CodeChallenge: challenge(verifier), CodeChallengeMethod: "S256", Scope: scope, Resource: issuer + "/mcp",
	})
	require.NoError(t, err)

	return id
}

func codeFrom(t *testing.T, location string) string {
	t.Helper()
	u, err := url.Parse(location)
	require.NoError(t, err)
	require.Equal(t, "xyz", u.Query().Get("state"))
	require.Equal(t, issuer, u.Query().Get("iss"))

	return u.Query().Get("code")
}

func TestFullAuthorizationFlow(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	client := f.client(ctx, t)
	id := f.authorize(ctx, t, client, "")

	pending, err := f.svc.Pending(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "Claude", pending.ClientName)
	require.Equal(t, "https://claude.ai", pending.RedirectHost)
	require.Equal(t, domain.ScopeWrite, pending.Scope)

	location, err := f.svc.Decide(ctx, user, id, true, domain.ScopeWrite)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(location, "https://claude.ai/cb?"))
	code := codeFrom(t, location)

	issued, err := f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "https://claude.ai/cb", ClientID: client.ID, CodeVerifier: verifier, Resource: issuer + "/mcp"})
	require.NoError(t, err)
	require.Equal(t, 3600, issued.ExpiresIn)
	require.Equal(t, domain.ScopeWrite, issued.Scope)
	require.True(t, strings.HasPrefix(issued.AccessToken, "mneme_at_"))

	principal, err := f.svc.Verify(ctx, issued.AccessToken)
	require.NoError(t, err)
	require.Equal(t, user, principal.UserID)
	require.Equal(t, domain.ScopeWrite, principal.Scope)

	_, err = f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "https://claude.ai/cb", ClientID: client.ID, CodeVerifier: verifier})
	require.ErrorContains(t, err, "invalid_grant")

	refreshed, err := f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "refresh_token", RefreshToken: issued.RefreshToken, ClientID: client.ID})
	require.NoError(t, err)
	require.NotEqual(t, issued.AccessToken, refreshed.AccessToken)
	_, err = f.svc.Verify(ctx, issued.AccessToken)
	require.ErrorIs(t, err, domain.ErrUnauthorized)
	_, err = f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "refresh_token", RefreshToken: issued.RefreshToken, ClientID: client.ID})
	require.ErrorContains(t, err, "invalid_grant")

	f.now = f.now.Add(2 * time.Hour)
	_, err = f.svc.Verify(ctx, refreshed.AccessToken)
	require.ErrorIs(t, err, domain.ErrUnauthorized)

	require.NoError(t, f.svc.Revoke(ctx, refreshed.RefreshToken))
	list, err := f.svc.List(ctx, user)
	require.NoError(t, err)
	require.Empty(t, list)
}

func TestUserCanNarrowButNotWidenScope(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	client := f.client(ctx, t)

	readID := f.authorize(ctx, t, client, "decks:read")
	location, err := f.svc.Decide(ctx, user, readID, true, domain.ScopeWrite)
	require.NoError(t, err)
	issued, err := f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "authorization_code", Code: codeFrom(t, location), RedirectURI: "https://claude.ai/cb", ClientID: client.ID, CodeVerifier: verifier})
	require.NoError(t, err)
	require.Equal(t, domain.ScopeRead, issued.Scope)

	writeID := f.authorize(ctx, t, client, "decks:read decks:write")
	location, err = f.svc.Decide(ctx, user, writeID, true, domain.ScopeRead)
	require.NoError(t, err)
	issued, err = f.svc.Exchange(ctx, usecase.TokenRequest{GrantType: "authorization_code", Code: codeFrom(t, location), RedirectURI: "https://claude.ai/cb", ClientID: client.ID, CodeVerifier: verifier})
	require.NoError(t, err)
	require.Equal(t, domain.ScopeRead, issued.Scope)
}

func TestDenyRedirectsWithError(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.authorize(ctx, t, f.client(ctx, t), "")

	location, err := f.svc.Decide(ctx, user, id, false, domain.ScopeRead)

	require.NoError(t, err)
	u, _ := url.Parse(location)
	require.Equal(t, "access_denied", u.Query().Get("error"))
	require.Equal(t, "xyz", u.Query().Get("state"))
	_, err = f.svc.Decide(ctx, user, id, true, domain.ScopeRead)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestAuthorizeRejections(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	client := f.client(ctx, t)
	base := usecase.AuthorizeParams{ResponseType: "code", ClientID: client.ID, RedirectURI: "https://claude.ai/cb", CodeChallenge: challenge(verifier), CodeChallengeMethod: "S256"}

	for name, tc := range map[string]struct {
		mutate   func(*usecase.AuthorizeParams)
		redirect bool
		code     string
	}{
		"unknown client":   {func(p *usecase.AuthorizeParams) { p.ClientID = "mcp_nope" }, false, "invalid_client"},
		"foreign redirect": {func(p *usecase.AuthorizeParams) { p.RedirectURI = "https://evil.example/cb" }, false, "invalid_request"},
		"implicit flow":    {func(p *usecase.AuthorizeParams) { p.ResponseType = "token" }, true, "unsupported_response_type"},
		"plain pkce":       {func(p *usecase.AuthorizeParams) { p.CodeChallengeMethod = "plain" }, true, "invalid_request"},
		"no pkce":          {func(p *usecase.AuthorizeParams) { p.CodeChallenge = "" }, true, "invalid_request"},
		"other resource":   {func(p *usecase.AuthorizeParams) { p.Resource = "https://other.example/mcp" }, true, "invalid_target"},
	} {
		t.Run(name, func(t *testing.T) {
			p := base
			tc.mutate(&p)
			_, err := f.svc.Authorize(ctx, p)
			require.ErrorContains(t, err, tc.code)
			_, isRedirect := errors.AsType[*usecase.RedirectError](err)
			require.Equal(t, tc.redirect, isRedirect)
		})
	}
}

func TestExchangeChecksCodeBinding(t *testing.T) {
	ctx := context.Background()

	for name, tc := range map[string]struct {
		req   func(code, client string) usecase.TokenRequest
		after time.Duration
	}{
		"wrong verifier": {func(code, client string) usecase.TokenRequest {
			return usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "https://claude.ai/cb", ClientID: client, CodeVerifier: strings.Repeat("x", 50)}
		}, 0},
		"wrong redirect": {func(code, client string) usecase.TokenRequest {
			return usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "http://localhost:3000/callback", ClientID: client, CodeVerifier: verifier}
		}, 0},
		"wrong client": {func(code, _ string) usecase.TokenRequest {
			return usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "https://claude.ai/cb", ClientID: "mcp_other", CodeVerifier: verifier}
		}, 0},
		"expired": {func(code, client string) usecase.TokenRequest {
			return usecase.TokenRequest{GrantType: "authorization_code", Code: code, RedirectURI: "https://claude.ai/cb", ClientID: client, CodeVerifier: verifier}
		}, 3 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			client := f.client(ctx, t)
			location, err := f.svc.Decide(ctx, user, f.authorize(ctx, t, client, ""), true, domain.ScopeWrite)
			require.NoError(t, err)
			f.now = f.now.Add(tc.after)

			_, err = f.svc.Exchange(ctx, tc.req(codeFrom(t, location), client.ID))

			require.ErrorContains(t, err, "invalid_grant")
		})
	}
}

func TestRegisterValidatesRedirects(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Register(context.Background(), "x", []string{"http://evil.example/cb"})
	require.ErrorContains(t, err, "invalid_redirect_uri")
	_, err = f.svc.Register(context.Background(), "x", nil)
	require.ErrorContains(t, err, "invalid_redirect_uri")
	client, err := f.svc.Register(context.Background(), " ", []string{"https://claude.ai/cb"})
	require.NoError(t, err)
	require.Equal(t, "MCP client", client.Name)
	require.True(t, strings.HasPrefix(client.ID, "mcp_"))
}

func TestPersonalTokens(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	created, err := f.svc.CreatePersonal(ctx, user, " laptop ", domain.ScopeRead)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(created.Secret, "mneme_pat_"))
	require.Equal(t, "laptop", created.Token.Name)
	require.Equal(t, created.Secret[:14], created.Token.Prefix)

	principal, err := f.svc.Verify(ctx, created.Secret)
	require.NoError(t, err)
	require.Equal(t, domain.ScopeRead, principal.Scope)

	f.now = f.now.Add(365 * 24 * time.Hour)
	_, err = f.svc.Verify(ctx, created.Secret)
	require.NoError(t, err)

	_, err = f.svc.CreatePersonal(ctx, user, "second", domain.ScopeWrite)
	require.NoError(t, err)
	_, err = f.svc.CreatePersonal(ctx, user, "third", domain.ScopeWrite)
	require.ErrorIs(t, err, domain.ErrTooMany)

	require.ErrorIs(t, f.svc.Delete(ctx, uuid.NewV7(), created.Token.ID), domain.ErrNotFound)
	require.NoError(t, f.svc.Delete(ctx, user, created.Token.ID))
	_, err = f.svc.Verify(ctx, created.Secret)
	require.ErrorIs(t, err, domain.ErrUnauthorized)

	require.NoError(t, f.svc.Forget(ctx, user))
	list, err := f.svc.List(ctx, user)
	require.NoError(t, err)
	require.Empty(t, list)
}

func TestVerifyRejectsGarbageWithoutLookup(t *testing.T) {
	f := newFixture(t)
	for _, bearer := range []string{"", "Bearer x", "mneme_rt_SECRET", "eyJhbGciOi"} {
		_, err := f.svc.Verify(context.Background(), bearer)
		require.ErrorIs(t, err, domain.ErrUnauthorized, bearer)
	}
}
