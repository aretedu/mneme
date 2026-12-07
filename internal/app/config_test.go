package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-users/internal/app"
)

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"MNEME_ACCOUNTS_DATABASE_URL":         "postgres://users:secret@localhost/users",
		"MNEME_IDENTITY_DATABASE_URL":         "postgres://users:secret@localhost/users",
		"MNEME_AGENTS_DATABASE_URL":           "postgres://users:secret@localhost/users",
		"MNEME_IDENTITY_PUBLIC_ORIGIN":        "http://localhost:5173",
		"MNEME_IDENTITY_GOOGLE_CLIENT_ID":     "client",
		"MNEME_IDENTITY_GOOGLE_CLIENT_SECRET": "very-secret",
		"MNEME_CARDS_GRPC_TARGET":             "cards:9090",
		"MNEME_DRIVE_GRPC_TARGET":             "drive:9090",
		"MNEME_AUDIO_GRPC_TARGET":             "audio:9090",
		"MNEME_POETRY_GRPC_TARGET":            "poetry:9090",
		"MNEME_ASSISTANT_GRPC_TARGET":         "assistant:9090",
		"MNEME_BILLING_GRPC_TARGET":           "billing:9090",
	}
	for k, v := range overrides {
		env[k] = v
	}

	return env
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := app.LoadConfig(environment(nil))

	require.NoError(t, err)
	require.Equal(t, "mneme-users", cfg.Telemetry.ServiceName)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, ":9090", cfg.GRPC.Addr)
	require.Equal(t, "https://accounts.google.com", cfg.Identity.GoogleIssuer)
	require.Equal(t, 720*time.Hour, cfg.Identity.SessionTTL)
	require.True(t, cfg.Identity.CookieSecure)
	require.Equal(t, "mneme_session", cfg.Identity.CookieName)
	require.Equal(t, 10*time.Second, cfg.Cards.Timeout)
	require.Equal(t, "drive:9090", cfg.Drive.GRPCTarget)
	require.Equal(t, "assistant:9090", cfg.Assistant.GRPCTarget)
	require.Equal(t, time.Hour, cfg.Agents.AccessTTL)
	require.Equal(t, "X-Agent-Scope", cfg.Agents.ScopeHeader)
}

func TestLoadConfigRequiresSecretsWithoutLeakingThem(t *testing.T) {
	for _, key := range []string{"MNEME_IDENTITY_GOOGLE_CLIENT_SECRET", "MNEME_IDENTITY_GOOGLE_CLIENT_ID", "MNEME_IDENTITY_PUBLIC_ORIGIN", "MNEME_CARDS_GRPC_TARGET", "MNEME_DRIVE_GRPC_TARGET", "MNEME_ASSISTANT_GRPC_TARGET", "MNEME_ACCOUNTS_DATABASE_URL", "MNEME_AGENTS_DATABASE_URL"} {
		t.Run(key, func(t *testing.T) {
			env := environment(nil)
			delete(env, key)

			_, err := app.LoadConfig(env)

			require.ErrorContains(t, err, key)
			require.NotContains(t, err.Error(), "very-secret")
			require.NotContains(t, err.Error(), "secret@")
		})
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	tests := map[string]string{
		"MNEME_IDENTITY_PUBLIC_ORIGIN": "localhost:5173",
		"MNEME_GRPC_SHUTDOWN_TIMEOUT":  "0s",
		"MNEME_CARDS_TIMEOUT":          "0s",
	}
	for key, raw := range tests {
		t.Run(key, func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{key: raw}))

			require.Error(t, err)
		})
	}
}
