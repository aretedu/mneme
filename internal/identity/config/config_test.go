package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-users/internal/identity/config"
)

func valid() config.Config {
	return config.Config{
		DatabaseURL:        "postgres://localhost/users",
		PublicOrigin:       "http://localhost:5173",
		GoogleIssuer:       "https://accounts.google.com",
		GoogleClientID:     "id",
		GoogleClientSecret: "secret",
		SessionTTL:         720 * time.Hour,
		SessionRenewAfter:  time.Hour,
		LoginTTL:           10 * time.Minute,
		CookieName:         "mneme_session",
		CookieSecure:       true,
	}
}

func TestValidConfig(t *testing.T) {
	cfg := valid()

	require.NoError(t, cfg.Validate())
	require.Equal(t, "http://localhost:5173/auth/google/callback", cfg.RedirectURL())
}

func TestInvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*config.Config)
		message string
	}{
		{"origin with path", func(c *config.Config) { c.PublicOrigin = "http://localhost:5173/app" }, "public origin must not contain a path"},
		{"origin without scheme", func(c *config.Config) { c.PublicOrigin = "localhost:5173" }, "public origin must be an http(s) origin"},
		{"issuer", func(c *config.Config) { c.GoogleIssuer = "accounts.google.com" }, "google issuer must be an http(s) url"},
		{"client id", func(c *config.Config) { c.GoogleClientID = " " }, "google client id is required"},
		{"secret", func(c *config.Config) { c.GoogleClientSecret = "" }, "google client secret is required"},
		{"ttl", func(c *config.Config) { c.SessionTTL = 0 }, "session ttl must be positive"},
		{"renew", func(c *config.Config) { c.SessionRenewAfter = c.SessionTTL }, "session renew after must be shorter than session ttl"},
		{"cookie", func(c *config.Config) { c.CookieName = "a=b" }, "cookie name is invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid()
			tt.mutate(&cfg)

			err := cfg.Validate()

			require.ErrorContains(t, err, "identity config")
			require.ErrorContains(t, err, tt.message)
			require.NotContains(t, err.Error(), "secret\"")
		})
	}
}
