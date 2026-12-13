package mneme_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/mneme"
)

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"MNEME_DATABASE_URL":                  "postgres://mneme:secret@localhost/mneme",
		"MNEME_IDENTITY_PUBLIC_ORIGIN":        "http://localhost:5173",
		"MNEME_IDENTITY_GOOGLE_CLIENT_ID":     "client",
		"MNEME_IDENTITY_GOOGLE_CLIENT_SECRET": "very-secret",
		"MNEME_STORAGE_ENDPOINT":              "localhost:9000",
		"MNEME_SUBSCRIPTIONS_FAKE_SECRET":     "fake-secret-0123456789",
		"MNEME_STORAGE_BUCKET":                "mneme",
		"MNEME_STORAGE_ACCESS_KEY":            "minio",
		"MNEME_STORAGE_SECRET_KEY":            "very-secret",
	}
	for k, v := range overrides {
		env[k] = v
	}

	return env
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := mneme.LoadConfig(environment(nil))

	require.NoError(t, err)
	require.Equal(t, "mneme", cfg.Telemetry.ServiceName)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, 120*time.Second, cfg.HTTP.WriteTimeout)
	require.Equal(t, 15*time.Second, cfg.HTTP.ReadTimeout)
	require.Equal(t, "https://accounts.google.com", cfg.Users.Identity.GoogleIssuer)
	require.Equal(t, 720*time.Hour, cfg.Users.Identity.SessionTTL)
	require.Equal(t, "X-Agent-Scope", cfg.Users.Agents.ScopeHeader)
	require.EqualValues(t, 134217728, cfg.Billing.Subscriptions.Free.StorageBytes)
}

func TestLoadConfigRequiresSecretsWithoutLeakingThem(t *testing.T) {
	for _, key := range []string{
		"MNEME_DATABASE_URL", "MNEME_IDENTITY_GOOGLE_CLIENT_SECRET", "MNEME_IDENTITY_GOOGLE_CLIENT_ID",
		"MNEME_IDENTITY_PUBLIC_ORIGIN",
	} {
		t.Run(key, func(t *testing.T) {
			env := environment(nil)
			delete(env, key)

			_, err := mneme.LoadConfig(env)

			require.ErrorContains(t, err, key)
			require.NotContains(t, err.Error(), "very-secret")
			require.NotContains(t, err.Error(), "secret@")
		})
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	for key, raw := range map[string]string{
		"MNEME_IDENTITY_PUBLIC_ORIGIN": "localhost:5173",
		"MNEME_HTTP_SHUTDOWN_TIMEOUT":  "0s",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := mneme.LoadConfig(environment(map[string]string{key: raw}))

			require.Error(t, err)
		})
	}
}

func TestSchemaURLSetsSearchPath(t *testing.T) {
	got, err := mneme.SchemaURL("postgres://u:p@db:5432/mneme?sslmode=disable", "cards")

	require.NoError(t, err)
	require.Equal(t, "postgres://u:p@db:5432/mneme?search_path=cards&sslmode=disable", got)
}
