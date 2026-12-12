package app_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/app"
	cardsconfig "github.com/aretedu/mneme-cards/internal/cards/config"
	decksconfig "github.com/aretedu/mneme-cards/internal/decks/config"
	pluginsconfig "github.com/aretedu/mneme-cards/internal/plugins/config"
	reviewconfig "github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
	"github.com/aretedu/mneme-kit/telemetry"
)

const databaseURL = "postgres://user:secret@localhost:5432/mneme"

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"MNEME_CARDS_DATABASE_URL":   databaseURL,
		"MNEME_DECKS_DATABASE_URL":   databaseURL,
		"MNEME_PLUGINS_DATABASE_URL": databaseURL,
		"MNEME_REVIEW_DATABASE_URL":  databaseURL,
		"MNEME_AUDIT_DATABASE_URL":   databaseURL,
		"MNEME_DRIVE_GRPC_TARGET":    "drive:9090",
		"MNEME_USERS_GRPC_TARGET":    "users:9090",
	}
	for key, value := range overrides {
		env[key] = value
	}

	return env
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := app.LoadConfig(environment(nil))

	require.NoError(t, err)
	require.Equal(t, app.Config{
		Base: service.Base{
			Log: service.Log{Level: slog.LevelInfo},
			HTTP: service.HTTP{
				Addr:              ":8080",
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       10 * time.Second,
				WriteTimeout:      10 * time.Second,
				IdleTimeout:       time.Minute,
				ShutdownTimeout:   10 * time.Second,
				MaxHeaderBytes:    16384,
			},
			Auth: service.Auth{UserIDHeader: "X-User-ID", RoleHeader: "X-User-Role"},
			Telemetry: telemetry.Config{
				ServiceName:      "mneme-cards",
				Environment:      "local",
				TraceSampleRatio: 1,
				MetricsInterval:  15 * time.Second,
			},
		},
		GRPC:    grpcx.ServerConfig{Addr: ":9090", ShutdownTimeout: 10 * time.Second},
		Drive:   service.Client{GRPCTarget: "drive:9090", Timeout: 30 * time.Second},
		Users:   service.Client{GRPCTarget: "users:9090", Timeout: 2 * time.Second},
		Cards:   cardsconfig.Config{MaxBodyBytes: 65536, MaxImageBytes: 10485760, DatabaseURL: databaseURL},
		Decks:   decksconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL},
		Plugins: pluginsconfig.Config{DatabaseURL: databaseURL},
		Review:  reviewconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL, NewCardsPerDay: 20, Algorithm: "fsrs", Retention: 0.9},
		Audit:   audit.Config{DatabaseURL: databaseURL, Retention: 8760 * time.Hour, PurgeEvery: 24 * time.Hour},
	}, cfg)
}

func TestLoadConfigOverrides(t *testing.T) {
	cfg, err := app.LoadConfig(environment(map[string]string{
		"MNEME_HTTP_ADDR":                    "127.0.0.1:9000",
		"MNEME_HTTP_READ_HEADER_TIMEOUT":     "1s",
		"MNEME_HTTP_READ_TIMEOUT":            "2s",
		"MNEME_HTTP_WRITE_TIMEOUT":           "3s",
		"MNEME_HTTP_IDLE_TIMEOUT":            "4m",
		"MNEME_HTTP_SHUTDOWN_TIMEOUT":        "5s",
		"MNEME_HTTP_MAX_HEADER_BYTES":        "4096",
		"MNEME_LOG_LEVEL":                    "debug",
		"MNEME_LOG_ADD_SOURCE":               "true",
		"MNEME_AUTH_USER_ID_HEADER":          "X-Gateway-User",
		"MNEME_CARDS_MAX_BODY_BYTES":         "2048",
		"MNEME_DECKS_MAX_BODY_BYTES":         "1024",
		"MNEME_REVIEW_MAX_BODY_BYTES":        "512",
		"MNEME_REVIEW_NEW_CARDS_PER_DAY":     "5",
		"MNEME_TELEMETRY_SERVICE_NAME":       "mneme-test",
		"MNEME_TELEMETRY_ENVIRONMENT":        "ci",
		"MNEME_TELEMETRY_TRACES_ENDPOINT":    "http://traces:10428/insert/opentelemetry/v1/traces",
		"MNEME_TELEMETRY_METRICS_ENDPOINT":   "http://metrics:8428/opentelemetry/v1/metrics",
		"MNEME_TELEMETRY_LOGS_ENDPOINT":      "http://logs:9428/insert/opentelemetry/v1/logs",
		"MNEME_TELEMETRY_TRACE_SAMPLE_RATIO": "0.25",
		"MNEME_TELEMETRY_METRICS_INTERVAL":   "5s",
	}))

	require.NoError(t, err)
	require.Equal(t, app.Config{
		Base: service.Base{
			Log: service.Log{Level: slog.LevelDebug, AddSource: true},
			HTTP: service.HTTP{
				Addr:              "127.0.0.1:9000",
				ReadHeaderTimeout: time.Second,
				ReadTimeout:       2 * time.Second,
				WriteTimeout:      3 * time.Second,
				IdleTimeout:       4 * time.Minute,
				ShutdownTimeout:   5 * time.Second,
				MaxHeaderBytes:    4096,
			},
			Auth: service.Auth{UserIDHeader: "X-Gateway-User", RoleHeader: "X-User-Role"},
			Telemetry: telemetry.Config{
				ServiceName:      "mneme-test",
				Environment:      "ci",
				TracesEndpoint:   "http://traces:10428/insert/opentelemetry/v1/traces",
				MetricsEndpoint:  "http://metrics:8428/opentelemetry/v1/metrics",
				LogsEndpoint:     "http://logs:9428/insert/opentelemetry/v1/logs",
				TraceSampleRatio: 0.25,
				MetricsInterval:  5 * time.Second,
			},
		},
		GRPC:    grpcx.ServerConfig{Addr: ":9090", ShutdownTimeout: 10 * time.Second},
		Drive:   service.Client{GRPCTarget: "drive:9090", Timeout: 30 * time.Second},
		Users:   service.Client{GRPCTarget: "users:9090", Timeout: 2 * time.Second},
		Cards:   cardsconfig.Config{MaxBodyBytes: 2048, MaxImageBytes: 10485760, DatabaseURL: databaseURL},
		Decks:   decksconfig.Config{MaxBodyBytes: 1024, DatabaseURL: databaseURL},
		Plugins: pluginsconfig.Config{DatabaseURL: databaseURL},
		Review:  reviewconfig.Config{MaxBodyBytes: 512, DatabaseURL: databaseURL, NewCardsPerDay: 5, Algorithm: "fsrs", Retention: 0.9},
		Audit:   audit.Config{DatabaseURL: databaseURL, Retention: 8760 * time.Hour, PurgeEvery: 24 * time.Hour},
	}, cfg)
}

func TestLoadConfigIgnoresVariablesWithoutPrefix(t *testing.T) {
	cfg, err := app.LoadConfig(environment(map[string]string{
		"ADDR":                 ":1",
		"HTTP_ADDR":            ":2",
		"MAX_BODY_BYTES":       "1",
		"MNEME_MAX_BODY_BYTES": "1",
	}))

	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, int64(65536), cfg.Cards.MaxBodyBytes)
}

func TestLoadConfigRequiresEveryModuleDatabaseURL(t *testing.T) {
	for _, key := range []string{"MNEME_CARDS_DATABASE_URL", "MNEME_DECKS_DATABASE_URL", "MNEME_REVIEW_DATABASE_URL"} {
		t.Run(key+"/unset", func(t *testing.T) {
			env := environment(nil)
			delete(env, key)

			_, err := app.LoadConfig(env)

			require.ErrorContains(t, err, key)
			require.NotContains(t, err.Error(), "secret")
		})

		t.Run(key+"/empty", func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{key: ""}))

			require.ErrorContains(t, err, key)
		})
	}
}

func TestLoadConfigDoesNotShareDatabaseURLs(t *testing.T) {
	_, err := app.LoadConfig(map[string]string{"MNEME_DATABASE_URL": databaseURL, "MNEME_CARDS_DATABASE_URL": databaseURL})

	require.ErrorContains(t, err, "MNEME_DECKS_DATABASE_URL")
	require.ErrorContains(t, err, "MNEME_REVIEW_DATABASE_URL")
	require.NotContains(t, err.Error(), "MNEME_CARDS_DATABASE_URL")
}

func TestLoadConfigRejectsBlankDatabaseURL(t *testing.T) {
	for _, key := range []string{"MNEME_CARDS_DATABASE_URL", "MNEME_DECKS_DATABASE_URL", "MNEME_REVIEW_DATABASE_URL"} {
		_, err := app.LoadConfig(environment(map[string]string{key: "   "}))

		require.ErrorContains(t, err, "database url is required", key)
	}
}

func TestLoadConfigRejectsUnparsableValues(t *testing.T) {
	for key, raw := range map[string]string{
		"MNEME_HTTP_READ_TIMEOUT":     "soon",
		"MNEME_CARDS_MAX_BODY_BYTES":  "lots",
		"MNEME_DECKS_MAX_BODY_BYTES":  "lots",
		"MNEME_REVIEW_MAX_BODY_BYTES": "lots",
		"MNEME_LOG_LEVEL":             "loud",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{key: raw}))

			require.Error(t, err)
			require.NotContains(t, err.Error(), "secret")
		})
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		key     string
		raw     string
		message string
	}{
		{key: "MNEME_HTTP_ADDR", raw: " ", message: "addr is required"},
		{key: "MNEME_HTTP_SHUTDOWN_TIMEOUT", raw: "0s", message: "shutdown timeout must be positive"},
		{key: "MNEME_HTTP_WRITE_TIMEOUT", raw: "-1s", message: "write timeout must be positive"},
		{key: "MNEME_CARDS_MAX_BODY_BYTES", raw: "0", message: "cards config: max body bytes must be positive"},
		{key: "MNEME_DECKS_MAX_BODY_BYTES", raw: "0", message: "decks config: max body bytes must be positive"},
		{key: "MNEME_REVIEW_MAX_BODY_BYTES", raw: "0", message: "review config: max body bytes must be positive"},
		{key: "MNEME_REVIEW_NEW_CARDS_PER_DAY", raw: "-1", message: "review config: new cards per day must not be negative"},
		{key: "MNEME_HTTP_MAX_HEADER_BYTES", raw: "0", message: "max header bytes must be positive"},
		{key: "MNEME_AUTH_USER_ID_HEADER", raw: " ", message: "user id header is required"},
		{key: "MNEME_TELEMETRY_TRACES_ENDPOINT", raw: "victoria-traces:10428", message: "traces endpoint: must be an http(s) url"},
		{key: "MNEME_TELEMETRY_TRACE_SAMPLE_RATIO", raw: "2", message: "trace sample ratio must be between 0 and 1"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			_, err := app.LoadConfig(environment(map[string]string{tt.key: tt.raw}))

			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestValidateReportsProblemsFromEverySection(t *testing.T) {
	err := app.Config{}.Validate()

	require.ErrorContains(t, err, "http config")
	require.ErrorContains(t, err, "auth config")
	require.ErrorContains(t, err, "telemetry config")
	require.ErrorContains(t, err, "cards config")
	require.ErrorContains(t, err, "decks config")
	require.ErrorContains(t, err, "review config")
}
