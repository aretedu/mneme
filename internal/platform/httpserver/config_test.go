package httpserver_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dev/mneme/internal/platform/httpserver"
)

func validConfig() httpserver.Config {
	return httpserver.Config{
		Addr:              ":8080",
		ReadHeaderTimeout: time.Second,
		ReadTimeout:       time.Second,
		WriteTimeout:      time.Second,
		IdleTimeout:       time.Second,
		ShutdownTimeout:   time.Second,
		MaxHeaderBytes:    1 << 10,
	}
}

func TestValidateAcceptsValidConfig(t *testing.T) {
	require.NoError(t, validConfig().Validate())
}

func TestValidateRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*httpserver.Config)
		message string
	}{
		{name: "blank addr", mutate: func(c *httpserver.Config) { c.Addr = " " }, message: "addr is required"},
		{name: "zero read header timeout", mutate: func(c *httpserver.Config) { c.ReadHeaderTimeout = 0 }, message: "read header timeout must be positive"},
		{name: "zero read timeout", mutate: func(c *httpserver.Config) { c.ReadTimeout = 0 }, message: "read timeout must be positive"},
		{name: "negative write timeout", mutate: func(c *httpserver.Config) { c.WriteTimeout = -time.Second }, message: "write timeout must be positive"},
		{name: "zero idle timeout", mutate: func(c *httpserver.Config) { c.IdleTimeout = 0 }, message: "idle timeout must be positive"},
		{name: "zero shutdown timeout", mutate: func(c *httpserver.Config) { c.ShutdownTimeout = 0 }, message: "shutdown timeout must be positive"},
		{name: "zero max header bytes", mutate: func(c *httpserver.Config) { c.MaxHeaderBytes = 0 }, message: "max header bytes must be positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.mutate(&cfg)

			require.ErrorContains(t, cfg.Validate(), tt.message)
		})
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	err := httpserver.Config{}.Validate()

	require.ErrorContains(t, err, "addr is required")
	require.ErrorContains(t, err, "read header timeout must be positive")
	require.ErrorContains(t, err, "shutdown timeout must be positive")
	require.ErrorContains(t, err, "max header bytes must be positive")
}
