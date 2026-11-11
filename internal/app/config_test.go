package app_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/app"
	cardsconfig "github.com/dev/anki/internal/cards/config"
	decksconfig "github.com/dev/anki/internal/decks/config"
	reviewconfig "github.com/dev/anki/internal/review/config"
)

const databaseURL = "postgres://user:secret@localhost:5432/anki"

func environment(overrides map[string]string) map[string]string {
	env := map[string]string{
		"ANKI_CARDS_DATABASE_URL":  databaseURL,
		"ANKI_DECKS_DATABASE_URL":  databaseURL,
		"ANKI_REVIEW_DATABASE_URL": databaseURL,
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
		Auth:   app.AuthConfig{UserIDHeader: "X-User-ID"},
		Cards:  cardsconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL},
		Decks:  decksconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL},
		Review: reviewconfig.Config{MaxBodyBytes: 65536, DatabaseURL: databaseURL, NewCardsPerDay: 20},
	}, cfg)
}

func TestLoadConfigOverrides(t *testing.T) {
	cfg, err := app.LoadConfig(environment(map[string]string{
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
		"ANKI_CARDS_MAX_BODY_BYTES":     "2048",
		"ANKI_DECKS_MAX_BODY_BYTES":     "1024",
		"ANKI_REVIEW_MAX_BODY_BYTES":    "512",
		"ANKI_REVIEW_NEW_CARDS_PER_DAY": "5",
	}))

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
		Auth:   app.AuthConfig{UserIDHeader: "X-Gateway-User"},
		Cards:  cardsconfig.Config{MaxBodyBytes: 2048, DatabaseURL: databaseURL},
		Decks:  decksconfig.Config{MaxBodyBytes: 1024, DatabaseURL: databaseURL},
		Review: reviewconfig.Config{MaxBodyBytes: 512, DatabaseURL: databaseURL, NewCardsPerDay: 5},
	}, cfg)
}

func TestLoadConfigIgnoresVariablesWithoutPrefix(t *testing.T) {
	cfg, err := app.LoadConfig(environment(map[string]string{
		"ADDR":                ":1",
		"HTTP_ADDR":           ":2",
		"MAX_BODY_BYTES":      "1",
		"ANKI_MAX_BODY_BYTES": "1",
	}))

	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, int64(65536), cfg.Cards.MaxBodyBytes)
}

func TestLoadConfigRequiresEveryModuleDatabaseURL(t *testing.T) {
	for _, key := range []string{"ANKI_CARDS_DATABASE_URL", "ANKI_DECKS_DATABASE_URL", "ANKI_REVIEW_DATABASE_URL"} {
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
	_, err := app.LoadConfig(map[string]string{"ANKI_DATABASE_URL": databaseURL, "ANKI_CARDS_DATABASE_URL": databaseURL})

	require.ErrorContains(t, err, "ANKI_DECKS_DATABASE_URL")
	require.ErrorContains(t, err, "ANKI_REVIEW_DATABASE_URL")
	require.NotContains(t, err.Error(), "ANKI_CARDS_DATABASE_URL")
}

func TestLoadConfigRejectsBlankDatabaseURL(t *testing.T) {
	for _, key := range []string{"ANKI_CARDS_DATABASE_URL", "ANKI_DECKS_DATABASE_URL", "ANKI_REVIEW_DATABASE_URL"} {
		_, err := app.LoadConfig(environment(map[string]string{key: "   "}))

		require.ErrorContains(t, err, "database url is required", key)
	}
}

func TestLoadConfigRejectsUnparsableValues(t *testing.T) {
	for key, raw := range map[string]string{
		"ANKI_HTTP_READ_TIMEOUT":     "soon",
		"ANKI_CARDS_MAX_BODY_BYTES":  "lots",
		"ANKI_DECKS_MAX_BODY_BYTES":  "lots",
		"ANKI_REVIEW_MAX_BODY_BYTES": "lots",
		"ANKI_LOG_LEVEL":             "loud",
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
		{key: "ANKI_HTTP_ADDR", raw: " ", message: "addr is required"},
		{key: "ANKI_HTTP_SHUTDOWN_TIMEOUT", raw: "0s", message: "shutdown timeout must be positive"},
		{key: "ANKI_HTTP_WRITE_TIMEOUT", raw: "-1s", message: "write timeout must be positive"},
		{key: "ANKI_CARDS_MAX_BODY_BYTES", raw: "0", message: "cards config: max body bytes must be positive"},
		{key: "ANKI_DECKS_MAX_BODY_BYTES", raw: "0", message: "decks config: max body bytes must be positive"},
		{key: "ANKI_REVIEW_MAX_BODY_BYTES", raw: "0", message: "review config: max body bytes must be positive"},
		{key: "ANKI_REVIEW_NEW_CARDS_PER_DAY", raw: "-1", message: "review config: new cards per day must not be negative"},
		{key: "ANKI_HTTP_MAX_HEADER_BYTES", raw: "0", message: "max header bytes must be positive"},
		{key: "ANKI_AUTH_USER_ID_HEADER", raw: " ", message: "user id header is required"},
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
	require.ErrorContains(t, err, "cards config")
	require.ErrorContains(t, err, "decks config")
	require.ErrorContains(t, err, "review config")
}
