package app_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/app"
	cardsconfig "github.com/dev/anki/internal/cards/config"
)

const databaseURL = "postgres://user:secret@localhost:5432/cards"

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{"ANKI_CARDS_DATABASE_URL": databaseURL})

	require.NoError(t, err)
	require.Equal(t, app.Config{
		Log: app.LogConfig{Level: slog.LevelInfo},
		HTTP: app.HTTPConfig{
			Addr:              ":8080",
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       time.Minute,
			ShutdownTimeout:   10 * time.Second,
			MaxHeaderBytes:    16384,
		},
		Auth:  app.AuthConfig{UserIDHeader: "X-User-ID"},
		Cards: cardsconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL},
	}, cfg)
}

func TestLoadConfigOverrides(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"ANKI_HTTP_ADDR":                "127.0.0.1:9000",
		"ANKI_HTTP_READ_HEADER_TIMEOUT": "1s",
		"ANKI_HTTP_READ_TIMEOUT":        "2s",
		"ANKI_HTTP_WRITE_TIMEOUT":       "3s",
		"ANKI_HTTP_IDLE_TIMEOUT":        "4m",
		"ANKI_HTTP_SHUTDOWN_TIMEOUT":    "5s",
		"ANKI_HTTP_MAX_HEADER_BYTES":    "4096",
		"ANKI_LOG_LEVEL":                "debug",
		"ANKI_LOG_ADD_SOURCE":           "true",
		"ANKI_AUTH_USER_ID_HEADER":      "X-Gateway-User",
		"ANKI_CARDS_DATABASE_URL":       databaseURL,
		"ANKI_CARDS_MAX_BODY_BYTES":     "2048",
	})

	require.NoError(t, err)
	require.Equal(t, app.Config{
		Log: app.LogConfig{Level: slog.LevelDebug, AddSource: true},
		HTTP: app.HTTPConfig{
			Addr:              "127.0.0.1:9000",
			ReadHeaderTimeout: time.Second,
			ReadTimeout:       2 * time.Second,
			WriteTimeout:      3 * time.Second,
			IdleTimeout:       4 * time.Minute,
			ShutdownTimeout:   5 * time.Second,
			MaxHeaderBytes:    4096,
		},
		Auth:  app.AuthConfig{UserIDHeader: "X-Gateway-User"},
		Cards: cardsconfig.Config{MaxBodyBytes: 2048, DatabaseURL: databaseURL},
	}, cfg)
}

func TestLoadConfigIgnoresVariablesWithoutPrefix(t *testing.T) {
	cfg, err := app.LoadConfig(map[string]string{
		"ANKI_CARDS_DATABASE_URL": databaseURL,
		"ADDR":                    ":1",
		"HTTP_ADDR":               ":2",
		"MAX_BODY_BYTES":          "1",
		"ANKI_MAX_BODY_BYTES":     "1",
	})

	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, int64(65536), cfg.Cards.MaxBodyBytes)
}

func TestLoadConfigRequiresCardsDatabaseURL(t *testing.T) {
	tests := []struct {
		name        string
		environment map[string]string
	}{
		{name: "unset", environment: map[string]string{}},
		{name: "empty", environment: map[string]string{"ANKI_CARDS_DATABASE_URL": ""}},
		{name: "global variable is not used", environment: map[string]string{"ANKI_DATABASE_URL": databaseURL}},
		{name: "other module variable is not used", environment: map[string]string{"ANKI_DECKS_DATABASE_URL": databaseURL}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := app.LoadConfig(tt.environment)

			require.ErrorContains(t, err, "ANKI_CARDS_DATABASE_URL")
			require.NotContains(t, err.Error(), "secret")
		})
	}
}

func TestLoadConfigRejectsBlankDatabaseURL(t *testing.T) {
	_, err := app.LoadConfig(map[string]string{"ANKI_CARDS_DATABASE_URL": "   "})

	require.ErrorContains(t, err, "database url is required")
}

func TestLoadConfigRejectsUnparsableValues(t *testing.T) {
	for key, raw := range map[string]string{
		"ANKI_HTTP_READ_TIMEOUT":    "soon",
		"ANKI_CARDS_MAX_BODY_BYTES": "lots",
		"ANKI_LOG_LEVEL":            "loud",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := app.LoadConfig(map[string]string{"ANKI_CARDS_DATABASE_URL": databaseURL, key: raw})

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
		{key: "ANKI_HTTP_ADDR", raw: " ", message: "addr is required"},
		{key: "ANKI_HTTP_SHUTDOWN_TIMEOUT", raw: "0s", message: "shutdown timeout must be positive"},
		{key: "ANKI_HTTP_WRITE_TIMEOUT", raw: "-1s", message: "write timeout must be positive"},
		{key: "ANKI_CARDS_MAX_BODY_BYTES", raw: "0", message: "max body bytes must be positive"},
		{key: "ANKI_HTTP_MAX_HEADER_BYTES", raw: "0", message: "max header bytes must be positive"},
		{key: "ANKI_AUTH_USER_ID_HEADER", raw: " ", message: "user id header is required"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			_, err := app.LoadConfig(map[string]string{"ANKI_CARDS_DATABASE_URL": databaseURL, tt.key: tt.raw})

			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestValidateReportsProblemsFromEverySection(t *testing.T) {
	err := app.Config{}.Validate()

	require.ErrorContains(t, err, "http config")
	require.ErrorContains(t, err, "auth config")
	require.ErrorContains(t, err, "cards config")
}
