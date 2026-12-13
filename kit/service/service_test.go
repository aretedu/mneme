package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/service"
)

type config struct {
	service.Base

	Target string `env:"TARGET,required,notEmpty"`
	Flag   string `env:"FLAG" envDefault:"x"`
}

func (c config) Validate() error {
	return c.Base.Validate()
}

func load(env map[string]string) (config, error) {
	return service.Load[config]("mneme-test", env, map[string]string{"MNEME_HTTP_WRITE_TIMEOUT": "90s", "MNEME_FLAG": "default"})
}

func TestLoadAppliesDefaultsAndOverrides(t *testing.T) {
	cfg, err := load(map[string]string{"MNEME_TARGET": "here", "MNEME_FLAG": "env"})

	require.NoError(t, err)
	require.Equal(t, "mneme-test", cfg.Telemetry.ServiceName)
	require.Equal(t, 90*time.Second, cfg.HTTP.WriteTimeout)
	require.Equal(t, ":8080", cfg.HTTP.Addr)
	require.Equal(t, "X-User-ID", cfg.Auth.UserIDHeader)
	require.Equal(t, "X-User-Role", cfg.Auth.RoleHeader)
	require.Equal(t, "here", cfg.Target)
	require.Equal(t, "env", cfg.Flag)
}

func TestLoadValidates(t *testing.T) {
	_, err := load(map[string]string{})
	require.ErrorContains(t, err, "MNEME_TARGET")

	_, err = load(map[string]string{"MNEME_TARGET": "x", "MNEME_AUTH_USER_ID_HEADER": " "})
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
