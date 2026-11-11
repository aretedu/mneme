package telemetry_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	tracenoop "go.opentelemetry.io/otel/trace/noop"

	"github.com/dev/mneme/internal/platform/telemetry"
)

func validConfig() telemetry.Config {
	return telemetry.Config{ServiceName: "mneme", Environment: "test", TraceSampleRatio: 1, MetricsInterval: time.Second}
}

func TestValidate(t *testing.T) {
	require.NoError(t, validConfig().Validate())

	tests := []struct {
		name    string
		mutate  func(*telemetry.Config)
		message string
	}{
		{"service name", func(c *telemetry.Config) { c.ServiceName = " " }, "service name is required"},
		{"ratio below", func(c *telemetry.Config) { c.TraceSampleRatio = -0.1 }, "trace sample ratio must be between 0 and 1"},
		{"ratio above", func(c *telemetry.Config) { c.TraceSampleRatio = 1.1 }, "trace sample ratio must be between 0 and 1"},
		{"interval", func(c *telemetry.Config) { c.MetricsInterval = 0 }, "metrics interval must be positive"},
		{"traces endpoint", func(c *telemetry.Config) { c.TracesEndpoint = "victoria-traces:10428" }, "traces endpoint: must be an http(s) url"},
		{"metrics endpoint", func(c *telemetry.Config) { c.MetricsEndpoint = "ftp://metrics" }, "metrics endpoint: must be an http(s) url"},
		{"logs endpoint", func(c *telemetry.Config) { c.LogsEndpoint = "http://" }, "logs endpoint: must be an http(s) url"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.mutate(&cfg)

			err := cfg.Validate()

			require.ErrorContains(t, err, "telemetry config")
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestSetupWithoutEndpointsIsNoop(t *testing.T) {
	tel, err := telemetry.Setup(context.Background(), validConfig())

	require.NoError(t, err)
	require.Nil(t, tel.LogHandler())
	require.NoError(t, tel.Shutdown(context.Background()))
}

func TestSetupRejectsInvalidConfig(t *testing.T) {
	_, err := telemetry.Setup(context.Background(), telemetry.Config{})

	require.ErrorContains(t, err, "telemetry config")
}

func TestSetupExportsEverySignalOverOTLP(t *testing.T) {
	var (
		mu    sync.Mutex
		paths = map[string]int{}
	)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path]++
		mu.Unlock()
		require.Equal(t, "application/x-protobuf", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(collector.Close)
	t.Cleanup(func() {
		otel.SetTracerProvider(tracenoop.NewTracerProvider())
		otel.SetMeterProvider(metricnoop.NewMeterProvider())
	})

	cfg := validConfig()
	cfg.TracesEndpoint = collector.URL + "/insert/opentelemetry/v1/traces"
	cfg.MetricsEndpoint = collector.URL + "/opentelemetry/v1/metrics"
	cfg.LogsEndpoint = collector.URL + "/insert/opentelemetry/v1/logs"
	ctx := context.Background()

	tel, err := telemetry.Setup(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, tel.LogHandler())

	ctx, span := telemetry.Tracer("test").Start(ctx, "work")
	telemetry.Counter("test", "mneme.test.events", "{event}", "Test events").Add(ctx, 1)
	slog.New(tel.LogHandler()).InfoContext(ctx, "hello")
	span.End()

	require.NoError(t, tel.Shutdown(ctx))

	mu.Lock()
	defer mu.Unlock()
	require.Positive(t, paths["/insert/opentelemetry/v1/traces"])
	require.Positive(t, paths["/opentelemetry/v1/metrics"])
	require.Positive(t, paths["/insert/opentelemetry/v1/logs"])
}

func TestDurationViewAppliesFineBucketsToSecondsHistograms(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader), sdkmetric.WithView(telemetry.DurationView()))
	meter := provider.Meter("test")
	seconds, err := meter.Float64Histogram("op.duration", metric.WithUnit("s"))
	require.NoError(t, err)
	bytes, err := meter.Float64Histogram("op.size", metric.WithUnit("By"))
	require.NoError(t, err)
	seconds.Record(context.Background(), 0.0007)
	bytes.Record(context.Background(), 10)

	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(context.Background(), &rm))

	bounds := map[string][]float64{}
	for _, m := range rm.ScopeMetrics[0].Metrics {
		bounds[m.Name] = m.Data.(metricdata.Histogram[float64]).DataPoints[0].Bounds
	}
	require.Equal(t, telemetry.DurationBuckets, bounds["op.duration"])
	require.NotEqual(t, telemetry.DurationBuckets, bounds["op.size"])
}
