package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func base() map[string]string {
	return map[string]string{
		"MNEME_JOURNAL_DATABASE_URL":  "postgres://admin:admin@localhost:5432/admin",
		"MNEME_USERS_GRPC_TARGET":     "users:9090",
		"MNEME_CARDS_GRPC_TARGET":     "cards:9090",
		"MNEME_DRIVE_GRPC_TARGET":     "drive:9090",
		"MNEME_BILLING_GRPC_TARGET":   "billing:9090",
		"MNEME_ASSISTANT_GRPC_TARGET": "assistant:9090",
	}
}

func TestDefaults(t *testing.T) {
	cfg, err := LoadConfig(base())
	require.NoError(t, err)
	assert.Equal(t, "mneme-admin", cfg.Telemetry.ServiceName)
	assert.Equal(t, "X-User-Role", cfg.Auth.RoleHeader)
	assert.Equal(t, 8760*time.Hour, cfg.Journal.KeepViews)
	assert.Equal(t, 10*time.Second, cfg.Cards.Timeout)
}

func TestInvalid(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"no journal db":  {"MNEME_JOURNAL_DATABASE_URL": ""},
		"no users":       {"MNEME_USERS_GRPC_TARGET": ""},
		"short views":    {"MNEME_JOURNAL_KEEP_VIEWS": "1h"},
		"bad timeout":    {"MNEME_DRIVE_TIMEOUT": "-1s"},
		"no role header": {"MNEME_AUTH_ROLE_HEADER": " "},
	} {
		t.Run(name, func(t *testing.T) {
			e := base()
			for k, v := range env {
				e[k] = v
			}

			_, err := LoadConfig(e)
			require.Error(t, err)
		})
	}
}
