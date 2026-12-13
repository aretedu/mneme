package domain_test

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/agents/domain"
)

func TestScopes(t *testing.T) {
	require.Equal(t, domain.ScopeWrite, domain.ScopeFromOAuth(""))
	require.Equal(t, domain.ScopeWrite, domain.ScopeFromOAuth("openid decks:read decks:write"))
	require.Equal(t, domain.ScopeRead, domain.ScopeFromOAuth("decks:read"))
	require.Equal(t, "decks:read decks:write", domain.ScopeWrite.OAuth())
	require.Equal(t, "decks:read", domain.ScopeRead.OAuth())
	require.True(t, domain.ScopeWrite.Allows(domain.ScopeRead))
	require.False(t, domain.ScopeRead.Allows(domain.ScopeWrite))
	_, err := domain.ParseScope("admin")
	require.Error(t, err)
}

func TestValidateRedirectURI(t *testing.T) {
	for _, ok := range []string{
		"https://claude.ai/api/mcp/auth_callback",
		"http://localhost:33418/callback",
		"http://127.0.0.1/cb",
		"http://[::1]:8080/cb",
		"cursor://anysphere.cursor-retrieval/oauth/callback",
		"com.example.app:/oauth",
	} {
		require.NoError(t, domain.ValidateRedirectURI(ok), ok)
	}

	for _, bad := range []string{
		"",
		"/relative",
		"http://evil.example/cb",
		"https://user:pw@example.com/cb",
		"https://example.com/cb#frag",
		"javascript:alert(1)",
		"data:text/html,x",
		"file:///etc/passwd",
		"https://" + strings.Repeat("a", 2100),
	} {
		require.Error(t, domain.ValidateRedirectURI(bad), bad)
	}
}

func TestRedirectMatches(t *testing.T) {
	registered := []string{"https://claude.ai/cb", "http://localhost:3000/callback"}
	require.True(t, domain.RedirectMatches(registered, "https://claude.ai/cb"))
	require.True(t, domain.RedirectMatches(registered, "http://localhost:51234/callback"))
	require.False(t, domain.RedirectMatches(registered, "http://localhost:51234/other"))
	require.False(t, domain.RedirectMatches(registered, "https://claude.ai/cb/../x"))
	require.False(t, domain.RedirectMatches(registered, "http://127.0.0.1:3000/callback"))
}

func TestPKCE(t *testing.T) {
	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	require.True(t, domain.ValidChallenge(challenge))
	require.True(t, domain.VerifyPKCE(verifier, challenge))
	require.False(t, domain.VerifyPKCE(strings.Repeat("w", 43), challenge))
	require.False(t, domain.VerifyPKCE("short", challenge))
	require.False(t, domain.ValidChallenge("plain-text"))
}

func TestCleanName(t *testing.T) {
	name, err := domain.CleanName("  Claude Code ")
	require.NoError(t, err)
	require.Equal(t, "Claude Code", name)

	for _, bad := range []string{" ", strings.Repeat("я", 101), "bad\x00name"} {
		_, err := domain.CleanName(bad)
		require.Error(t, err)
	}
}
