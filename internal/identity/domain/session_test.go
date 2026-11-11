package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-users/internal/identity/domain"
)

func TestSafeReturnTo(t *testing.T) {
	tests := map[string]string{
		"":                       "/",
		"/":                      "/",
		"/decks?tab=review":      "/decks?tab=review",
		"https://evil.example":   "/",
		"//evil.example":         "/",
		"/\\evil.example":        "/",
		"/path\\with\\backslash": "/",
		"/line\nbreak":           "/",
		"decks":                  "/",
		"javascript:alert(1)":    "/",
	}
	for raw, want := range tests {
		require.Equal(t, want, domain.SafeReturnTo(raw), raw)
	}
}

func TestHashTokenIsStable(t *testing.T) {
	require.Equal(t, domain.HashToken("abc"), domain.HashToken("abc"))
	require.NotEqual(t, domain.HashToken("abc"), domain.HashToken("abd"))
	require.Len(t, domain.HashToken("abc"), 32)
}

func TestSessionLifetime(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	s := domain.Session{ExpiresAt: now.Add(time.Minute), LastSeenAt: now.Add(-2 * time.Hour)}

	require.True(t, s.Active(now))
	require.False(t, s.Active(now.Add(time.Minute)))
	require.True(t, s.NeedsRenewal(now, time.Hour))
	require.False(t, s.NeedsRenewal(now, 3*time.Hour))
}
