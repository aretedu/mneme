package logging_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-kit/logging"
)

func decodeLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	var out []map[string]any

	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}

		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry), line)
		out = append(out, entry)
	}

	return out
}

func TestNewWritesJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{Level: slog.LevelInfo})

	logger.Info("hello", "answer", 42)

	lines := decodeLines(t, &buf)
	require.Len(t, lines, 1)
	require.Equal(t, "hello", lines[0]["msg"])
	require.Equal(t, "INFO", lines[0]["level"])
	require.EqualValues(t, 42, lines[0]["answer"])
}

func TestNewRespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{Level: slog.LevelWarn})

	logger.Info("skipped")
	logger.Warn("kept")

	lines := decodeLines(t, &buf)
	require.Len(t, lines, 1)
	require.Equal(t, "kept", lines[0]["msg"])
}

func TestNewWritesTimeInUTC(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})

	logger.Info("hello")

	lines := decodeLines(t, &buf)
	ts, err := time.Parse(time.RFC3339Nano, lines[0]["time"].(string))
	require.NoError(t, err)
	_, offset := ts.Zone()
	require.Zero(t, offset)
}

func TestNewAddsSource(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{AddSource: true})

	logger.Info("hello")

	require.Contains(t, decodeLines(t, &buf)[0], "source")
}

func TestContextAttrsAreAdded(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{}).With("component", "test").WithGroup("g")
	ctx := logging.WithAttrs(context.Background(), slog.String("request_id", "abc"))
	ctx = logging.WithAttrs(ctx, slog.String("user", "u1"))

	logger.InfoContext(ctx, "hello")

	line := decodeLines(t, &buf)[0]
	require.Equal(t, "test", line["component"])
	group, ok := line["g"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "abc", group["request_id"])
	require.Equal(t, "u1", group["user"])
}

func TestWithAttrsDoesNotLeakIntoParentContext(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	parent := logging.WithAttrs(context.Background(), slog.String("a", "1"))
	_ = logging.WithAttrs(parent, slog.String("b", "2"))

	logger.InfoContext(parent, "hello")

	line := decodeLines(t, &buf)[0]
	require.Equal(t, "1", line["a"])
	require.NotContains(t, line, "b")
}

func TestAnnotateReachesLogsOfTheScopeOwner(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	outer := logging.WithScope(context.Background())
	inner := logging.WithAttrs(logging.WithScope(outer), slog.String("only", "inner"))

	logging.Annotate(inner, slog.String("user_id", "u1"))
	logger.InfoContext(outer, "done")

	line := decodeLines(t, &buf)[0]
	require.Equal(t, "u1", line["user_id"])
	require.NotContains(t, line, "only")
}

func TestAnnotateWithoutScopeIsIgnored(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	ctx := context.Background()

	logging.Annotate(ctx, slog.String("user_id", "u1"))
	logger.InfoContext(ctx, "done")

	require.NotContains(t, decodeLines(t, &buf)[0], "user_id")
}

func TestAnnotateIsSafeForConcurrentUse(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	ctx := logging.WithScope(context.Background())

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			logging.Annotate(ctx, slog.Int("n", i))
			logger.InfoContext(ctx, "tick")
		})
	}

	wg.Wait()

	require.Len(t, decodeLines(t, &buf), 10)
}

func TestDurationsAreHumanReadable(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})

	logger.Info("waited", "timeout", 10*time.Second, slog.Group("g", "d", 1500*time.Millisecond))

	line := decodeLines(t, &buf)[0]
	require.Equal(t, "10s", line["timeout"])
	require.Equal(t, "1.5s", line["g"].(map[string]any)["d"])
}

func TestTraceIDsAreAddedFromContext(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	require.NoError(t, err)
	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	require.NoError(t, err)
	ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	}))

	logger.InfoContext(ctx, "traced")
	logger.Info("untraced")

	lines := decodeLines(t, &buf)
	require.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", lines[0]["trace_id"])
	require.Equal(t, "00f067aa0ba902b7", lines[0]["span_id"])
	require.NotContains(t, lines[1], "trace_id")
}

type captured struct {
	mu      sync.Mutex
	records []slog.Record
	attrs   []slog.Attr
}

type captureHandler struct {
	store *captured
	attrs []slog.Attr
}

func (h captureHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h captureHandler) Handle(_ context.Context, r slog.Record) error {
	h.store.mu.Lock()
	defer h.store.mu.Unlock()
	h.store.records = append(h.store.records, r)
	h.store.attrs = append(h.store.attrs, h.attrs...)

	return nil
}

func (h captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return captureHandler{store: h.store, attrs: append(append([]slog.Attr(nil), h.attrs...), attrs...)}
}

func (h captureHandler) WithGroup(string) slog.Handler { return h }

func TestExtraHandlersGetContextAttrsAndRespectLevel(t *testing.T) {
	var buf bytes.Buffer
	store := &captured{}
	logger := logging.New(&buf, logging.Config{Level: slog.LevelInfo}, nil, captureHandler{store: store})
	ctx := logging.WithScope(context.Background())
	logging.Annotate(ctx, slog.String("route", "GET /x"))

	logger.DebugContext(ctx, "hidden")
	logger.With("component", "test").InfoContext(ctx, "shown")

	require.Len(t, decodeLines(t, &buf), 1)
	require.Len(t, store.records, 1)
	record := store.records[0]
	require.Equal(t, "shown", record.Message)

	var route string
	record.Attrs(func(a slog.Attr) bool {
		if a.Key == "route" {
			route = a.Value.String()
		}

		return true
	})
	require.Equal(t, "GET /x", route)
	require.Equal(t, []slog.Attr{slog.String("component", "test")}, store.attrs)
}

func TestContextAttrsNeverDuplicateRecordKeys(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Config{})
	ctx := logging.WithScope(logging.WithAttrs(context.Background(), slog.String("request_id", "r1")))
	logging.Annotate(ctx, slog.String("user_id", "from-scope"), slog.String("route", "GET /x"))
	logging.Annotate(ctx, slog.String("route", "GET /y"))

	logger.InfoContext(ctx, "deleted", "user_id", "explicit")

	line := strings.TrimSpace(buf.String())
	require.Equal(t, 1, strings.Count(line, `"user_id"`))
	require.Equal(t, 1, strings.Count(line, `"route"`))
	entry := decodeLines(t, &buf)[0]
	require.Equal(t, "explicit", entry["user_id"])
	require.Equal(t, "GET /x", entry["route"])
	require.Equal(t, "r1", entry["request_id"])
}
