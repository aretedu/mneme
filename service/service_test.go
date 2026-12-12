package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/service"
)

type config struct {
	service.Base

	Cards service.Client `envPrefix:"CARDS_"`
	Flag  string         `env:"FLAG" envDefault:"x"`
}

func (c config) Validate() error {
	return errors.Join(c.Base.Validate(), c.Cards.Validate("cards"))
}

func load(env map[string]string) (config, error) {
	return service.Load[config]("mneme-test", env, map[string]string{"MNEME_HTTP_WRITE_TIMEOUT": "90s", "MNEME_FLAG": "default"})
}

func TestLoadAppliesDefaultsAndOverrides(t *testing.T) {
	cfg, err := load(map[string]string{"MNEME_CARDS_GRPC_TARGET": "cards:9090", "MNEME_FLAG": "env"})

	require.NoError(t, err)
	require.Equal(t, "mneme-test", cfg.Telemetry.ServiceName)
	require.Equal(t, 90*time.Second, cfg.HTTP.WriteTimeout)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, "X-User-ID", cfg.Auth.UserIDHeader)
	require.Equal(t, "X-User-Role", cfg.Auth.RoleHeader)
	require.Equal(t, 10*time.Second, cfg.Cards.Timeout)
	require.Equal(t, "env", cfg.Flag)
}

func TestLoadValidates(t *testing.T) {
	_, err := load(map[string]string{})
	require.ErrorContains(t, err, "MNEME_CARDS_GRPC_TARGET")

	_, err = load(map[string]string{"MNEME_CARDS_GRPC_TARGET": "cards:9090", "MNEME_CARDS_TIMEOUT": "-1s"})
	require.ErrorContains(t, err, "cards config: timeout must be positive")

	_, err = load(map[string]string{"MNEME_CARDS_GRPC_TARGET": "x", "MNEME_AUTH_USER_ID_HEADER": " "})
	require.ErrorContains(t, err, "user id header is required")
}

func TestRuntimeClosesInReverseOrder(t *testing.T) {
	rt := &service.Runtime{}

	var order []int
	rt.OnClose(func() { order = append(order, 1) })
	rt.OnClose(func() { order = append(order, 2) })

	rt.Close()
	rt.Close()

	require.Equal(t, []int{2, 1}, order)
}

func TestServeRunsWorkersAndStopsOnError(t *testing.T) {
	boom := errors.New("boom")
	err := service.Serve(context.Background(), service.HTTP{}, service.App{Workers: []func(context.Context) error{
		func(ctx context.Context) error { <-ctx.Done(); return nil },
		func(context.Context) error { return boom },
	}})
	require.ErrorIs(t, err, boom)
}

func TestHandlerAndRouter(t *testing.T) {
	mux := http.NewServeMux()
	guarded := 0
	router := service.Router{Mux: mux, Middleware: func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			guarded++
			next.ServeHTTP(w, r)
		})
	}}
	router.Handle("GET /private", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	mux.HandleFunc("GET /public", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := service.Handler(mux)

	for path, status := range map[string]int{"/private": http.StatusTeapot, "/public": http.StatusNoContent} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
		require.Equal(t, status, rec.Code)
		require.NotEmpty(t, rec.Header().Get("X-Request-Id"))
	}

	require.Equal(t, 1, guarded)
}
