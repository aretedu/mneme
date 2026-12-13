package grpcx_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-kit/grpcx"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())

	return addr
}

func TestValidate(t *testing.T) {
	require.NoError(t, grpcx.ServerConfig{Addr: ":1", ShutdownTimeout: time.Second}.Validate())

	err := grpcx.ServerConfig{}.Validate()

	require.ErrorContains(t, err, "addr is required")
	require.ErrorContains(t, err, "shutdown timeout must be positive")
}

func TestRunServesAndStopsOnCancel(t *testing.T) {
	addr := freeAddr(t)
	srv := grpcx.NewServer()
	healthpb.RegisterHealthServer(srv, health.NewServer())
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- grpcx.Run(ctx, grpcx.ServerConfig{Addr: addr, ShutdownTimeout: time.Second}, srv) }()

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := healthpb.NewHealthClient(conn)
	require.Eventually(t, func() bool {
		resp, err := client.Check(context.Background(), &healthpb.HealthCheckRequest{})
		return err == nil && resp.GetStatus() == healthpb.HealthCheckResponse_SERVING
	}, 2*time.Second, 20*time.Millisecond)

	cancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
}

func TestRunReportsListenError(t *testing.T) {
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })

	err = grpcx.Run(context.Background(), grpcx.ServerConfig{Addr: l.Addr().String(), ShutdownTimeout: time.Second}, grpcx.NewServer())

	require.ErrorContains(t, err, "listen")
}

type panicking struct {
	healthpb.UnimplementedHealthServer
}

func (panicking) Check(context.Context, *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	panic("boom")
}

func TestPanicsBecomeInternalErrors(t *testing.T) {
	addr := freeAddr(t)
	srv := grpcx.NewServer()
	healthpb.RegisterHealthServer(srv, panicking{})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	go func() { _ = grpcx.Run(ctx, grpcx.ServerConfig{Addr: addr, ShutdownTimeout: time.Second}, srv) }()
	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	var callErr error
	require.Eventually(t, func() bool {
		_, callErr = healthpb.NewHealthClient(conn).Check(context.Background(), &healthpb.HealthCheckRequest{}, grpc.WaitForReady(true))
		return callErr != nil
	}, 2*time.Second, 20*time.Millisecond)

	require.Equal(t, codes.Internal, status.Code(callErr))
}
