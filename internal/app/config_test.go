package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/app"
)

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"MNEME_CARDS_GRPC_TARGET":      "cards:9090",
		"MNEME_BILLING_GRPC_TARGET":    "billing:9090",
		"MNEME_PUBLIC_ORIGIN":          "https://mneme.test",
		"MNEME_GRPC_ADDR":              ":9090",
		"MNEME_CONCIERGE_DATABASE_URL": "postgres://assistant@db/assistant",
		"MNEME_USAGE_DATABASE_URL":     "postgres://assistant@db/assistant",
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
	require.Equal(t, int64(10000), cfg.Usage.DailyMicros)
	prices, err := cfg.Usage.PriceList()
	require.NoError(t, err)
	haiku, ok := prices.For("claude-haiku-5-5")
	require.True(t, ok)
	require.Equal(t, 0.10, haiku.Input)
	_, ok = prices.For("jev-1.14.0")
	require.True(t, ok)
	require.Equal(t, 120*time.Second, cfg.HTTP.WriteTimeout)
	require.Equal(t, "X-Agent-Scope", cfg.Agent.ScopeHeader)
	require.Equal(t, "claude-haiku-5-5", cfg.Concierge.ClaudeModel)
	require.Equal(t, "jev-1.14.0", cfg.Concierge.JevModel)
	require.Equal(t, 0.70, cfg.Concierge.RouteMin)
	require.Empty(t, cfg.Concierge.JevAPIKey)
}

func TestLoadConfigReadsDevelopers(t *testing.T) {
	cfg, err := app.LoadConfig(environment(map[string]string{"MNEME_CONCIERGE_DEVELOPER_IDS": "0190c1c0-0000-7000-8000-000000000001, 0190c1c0-0000-7000-8000-000000000002"}))
	require.NoError(t, err)
	devs, err := cfg.Concierge.Developers()
	require.NoError(t, err)
	require.Len(t, devs, 2)
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	for key, value := range map[string]string{
		"MNEME_PUBLIC_ORIGIN":           "https://mneme.test/app",
		"MNEME_EDITOR_GEMINI_MODEL":     "../other",
		"MNEME_EDITOR_GEMINI_ENDPOINT":  "ftp://x",
		"MNEME_EDITOR_PER_MINUTE":       "0",
		"MNEME_USAGE_PRICES":            "haiku=free",
		"MNEME_USAGE_DAILY_MICROS":      "0",
		"MNEME_USAGE_KEEP":              "1h",
		"MNEME_USAGE_DATABASE_URL":      "",
		"MNEME_EDITOR_CLAUDE_MODEL":     "a/b",
		"MNEME_EDITOR_CLAUDE_EFFORT":    "huge",
		"MNEME_CARDS_TIMEOUT":           "-1s",
		"MNEME_AUTH_SCOPE_HEADER":       " ",
		"MNEME_CONCIERGE_DEVELOPER_IDS": "admin",
		"MNEME_CONCIERGE_ROUTE_MIN":     "1.5",
		"MNEME_CONCIERGE_CLAUDE_EFFORT": "huge",
		"MNEME_CONCIERGE_WEBHOOK_URL":   "ftp://x",
		"MNEME_CONCIERGE_DATABASE_URL":  "",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{key: value}))
			require.Error(t, err)
		})
	}
}

func TestLoadConfigNeverPrintsTheKey(t *testing.T) {
	_, err := app.LoadConfig(environment(map[string]string{
		"MNEME_EDITOR_GEMINI_API_KEY":       "AIza-secret",
		"MNEME_CONCIERGE_ANTHROPIC_API_KEY": "sk-ant-secret",
		"MNEME_CONCIERGE_JEV_API_KEY":       "jev-secret",
		"MNEME_EDITOR_PER_MINUTE":           "0",
	}))
	require.Error(t, err)
	for _, secret := range []string{"AIza-secret", "sk-ant-secret", "jev-secret"} {
		require.NotContains(t, err.Error(), secret)
	}
}
