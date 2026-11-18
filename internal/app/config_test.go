package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/app"
)

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"MNEME_CARDS_GRPC_TARGET": "cards:9090",
		"MNEME_PUBLIC_ORIGIN":     "https://mneme.test",
	}
	for k, v := range overrides {
		env[k] = v
	}
	return env
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := app.LoadConfig(environment(nil))

	require.NoError(t, err)
	require.Equal(t, "mneme-assistant", cfg.Telemetry.ServiceName)
	require.Equal(t, "gemini-2.5-flash", cfg.Editor.GeminiModel)
	require.Empty(t, cfg.Editor.GeminiAPIKey)
	require.Equal(t, 50, cfg.Editor.DailyLimit)
	require.Equal(t, 120*time.Second, cfg.HTTP.WriteTimeout)
	require.Equal(t, "X-Agent-Scope", cfg.Agent.ScopeHeader)
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	for key, value := range map[string]string{
		"MNEME_PUBLIC_ORIGIN":          "https://mneme.test/app",
		"MNEME_EDITOR_GEMINI_MODEL":    "../other",
		"MNEME_EDITOR_GEMINI_ENDPOINT": "ftp://x",
		"MNEME_EDITOR_DAILY_LIMIT":     "0",
		"MNEME_CARDS_TIMEOUT":          "-1s",
		"MNEME_AUTH_SCOPE_HEADER":      " ",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{key: value}))
			require.Error(t, err)
		})
	}
}

func TestLoadConfigNeverPrintsTheKey(t *testing.T) {
	_, err := app.LoadConfig(environment(map[string]string{"MNEME_EDITOR_GEMINI_API_KEY": "AIza-secret", "MNEME_EDITOR_DAILY_LIMIT": "0"}))
	require.Error(t, err)
	require.NotContains(t, err.Error(), "AIza-secret")
}
