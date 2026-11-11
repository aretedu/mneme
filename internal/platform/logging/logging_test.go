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

	"github.com/dev/mneme/internal/platform/logging"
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
