package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/httpserver"
)

func TestRunRejectsInvalidConfig(t *testing.T) {
	err := httpserver.Run(context.Background(), httpserver.Config{}, http.NewServeMux())

	require.ErrorContains(t, err, "addr is required")
}

func TestRunReportsListenError(t *testing.T) {
	occupied, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = occupied.Close() })

	cfg := validConfig()
	cfg.Addr = occupied.Addr().String()

	err = httpserver.Run(context.Background(), cfg, http.NewServeMux())

	require.ErrorContains(t, err, "listen")
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	cfg := validConfig()
	cfg.Addr = "127.0.0.1:0"
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- httpserver.Run(ctx, cfg, http.NewServeMux()) }()
	cancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after context cancellation")
	}
}
