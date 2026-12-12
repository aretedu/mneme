package app_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-drive/internal/app"
)

func environment() map[string]string {
	return map[string]string{
		"MNEME_FILES_DATABASE_URL":        "postgres://drive@localhost/drive",
		"MNEME_AUDIT_DATABASE_URL":        "postgres://drive@localhost/drive",
		"MNEME_STORAGE_ENDPOINT":          "rustfs:9000",
		"MNEME_STORAGE_ACCESS_KEY":        "a",
		"MNEME_STORAGE_SECRET_KEY":        "b",
		"MNEME_STORAGE_BUCKET":            "mneme-drive",
		"MNEME_OWNERS_GRPC_TARGETS":       "cards=cards:9090,audio=audio:9090",
		"MNEME_BILLING_GRPC_TARGET":       "billing:9090",
		"MNEME_FILES_DEFAULT_QUOTA_BYTES": "1024",
	}
}

func TestLoadConfig(t *testing.T) {
	cfg, err := app.LoadConfig(environment())

	require.NoError(t, err)
	require.Equal(t, []string{"audio", "cards"}, cfg.Owners.Services())
	require.Equal(t, "cards:9090", cfg.Owners.Targets["cards"])
	require.Equal(t, int64(1024), cfg.Files.DefaultQuotaBytes)
	require.Equal(t, int64(25<<20), cfg.Files.MaxFileBytes)
	require.Equal(t, "mneme-drive", cfg.Telemetry.ServiceName)
}

func TestLoadConfigRejectsBadOwners(t *testing.T) {
	for name, value := range map[string]string{
		"missing":   "",
		"bad name":  "Cards=cards:9090",
		"no target": "cards=",
	} {
		t.Run(name, func(t *testing.T) {
			env := environment()
			env["MNEME_OWNERS_GRPC_TARGETS"] = value

			_, err := app.LoadConfig(env)

			require.Error(t, err)
		})
	}
}
