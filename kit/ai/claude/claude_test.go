package claude_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/ai/claude"
)

const (
	toolUse = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5","stop_reason":"tool_use","content":[{"type":"text","text":"Дивлюсь."},{"type":"tool_use","id":"toolu_1","name":"list_decks","input":{"limit":5}}],"usage":{"input_tokens":10,"output_tokens":5,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}`
	final   = `{"id":"msg_2","type":"message","role":"assistant","model":"claude-haiku-5-5","stop_reason":"end_turn","content":[{"type":"text","text":"Готово."}],"usage":{"input_tokens":20,"output_tokens":3,"cache_read_input_tokens":40,"cache_creation_input_tokens":7}}`
)

var listDecks = ai.Tool{Name: "list_decks", Description: "List decks", Schema: json.RawMessage(`{"type":"object","properties":{"limit":{"type":"integer"}},"required":["limit"]}`)}

func server(t *testing.T, responses ...string) (*httptest.Server, *[]map[string]any) {
	var (
		mu     sync.Mutex
		bodies []map[string]any
	)
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/messages", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)

		var body map[string]any
		require.NoError(t, json.Unmarshal(raw, &body))
		mu.Lock()
		bodies = append(bodies, body)
		resp := responses[n]
		n++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")

		if resp == "429" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`))

			return
		}

		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)

	return srv, &bodies
}

func TestRunLoopsThroughTools(t *testing.T) {
	srv, bodies := server(t, toolUse, final)
	c := claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL, Effort: "low"})

	var calls []ai.ToolCall
	out, err := c.Run(context.Background(), ai.Task{
		System: "system",
		Turns:  []ai.Turn{{Role: ai.RoleUser, Text: "покажи набори"}},
		Tools:  []ai.Tool{listDecks},
		Handle: func(_ context.Context, call ai.ToolCall) ai.ToolResult {
			calls = append(calls, call)
			return ai.ToolResult{Content: `[{"name":"Дієслова"}]`}
		},
	})
	require.NoError(t, err)
	require.Equal(t, ai.StopDone, out.Stopped)
	require.Equal(t, "Готово.", out.Text)
	require.Equal(t, 2, out.Steps)
	require.Equal(t, 30, out.Usage.InputTokens)
	require.Equal(t, 40, out.Usage.CacheReadTokens)
	require.Equal(t, 7, out.Usage.CacheWriteTokens)
	require.Len(t, calls, 1)
	require.JSONEq(t, `{"limit":5}`, string(calls[0].Input))

	first := (*bodies)[0]
	require.Equal(t, "claude-haiku-5-5", first["model"])
	require.Equal(t, map[string]any{"effort": "low"}, first["output_config"])
	require.Equal(t, map[string]any{"type": "ephemeral"}, first["cache_control"])
	tool := first["tools"].([]any)[0].(map[string]any)
	require.Equal(t, false, tool["input_schema"].(map[string]any)["additionalProperties"])
	second := (*bodies)[1]["messages"].([]any)
	require.Len(t, second, 3)
	result := second[2].(map[string]any)["content"].([]any)[0].(map[string]any)
	require.Equal(t, "tool_result", result["type"])
	require.Equal(t, "toolu_1", result["tool_use_id"])
}

func TestRunStopsAtStepLimit(t *testing.T) {
	srv, _ := server(t, toolUse)
	out, err := claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL}).Run(context.Background(), ai.Task{
		Turns:    []ai.Turn{{Role: ai.RoleUser, Text: "x"}},
		Tools:    []ai.Tool{listDecks},
		Handle:   func(context.Context, ai.ToolCall) ai.ToolResult { return ai.ToolResult{} },
		MaxSteps: 1,
	})
	require.NoError(t, err)
	require.Equal(t, ai.StopStepLimit, out.Stopped)
}

func TestRunReportsRefusalAndBusy(t *testing.T) {
	refusal := `{"id":"m","type":"message","role":"assistant","model":"claude-haiku-5-5","stop_reason":"refusal","content":[],"usage":{"input_tokens":1,"output_tokens":0,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}`
	srv, _ := server(t, refusal, "429")
	c := claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL})
	out, err := c.Run(context.Background(), ai.Task{Turns: []ai.Turn{{Role: ai.RoleUser, Text: "x"}}})
	require.NoError(t, err)
	require.Equal(t, ai.StopRefused, out.Stopped)
	_, err = c.Run(context.Background(), ai.Task{Turns: []ai.Turn{{Role: ai.RoleUser, Text: "x"}}})
	require.ErrorIs(t, err, ai.ErrBusy)
}

func sse(events ...string) string {
	var out strings.Builder

	for _, e := range events {
		var probe struct {
			Type string `json:"type"`
		}
		_ = json.Unmarshal([]byte(e), &probe)
		out.WriteString("event: " + probe.Type + "\ndata: " + e + "\n\n")
	}

	return out.String()
}

type capturedRequest struct {
	body map[string]any
}

func streamServer(t *testing.T, body string) (*httptest.Server, *capturedRequest) {
	got := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &got.body))
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return srv, got
}

func stream(text, stop string) string {
	quoted, _ := json.Marshal(text)

	return sse(
		`{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"claude-haiku-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":5,"output_tokens":0}}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":`+string(quoted)+`}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"`+stop+`"},"usage":{"output_tokens":7}}`,
		`{"type":"message_stop"}`,
	)
}

func TestGenerateStreamsStructuredJSON(t *testing.T) {
	srv, got := streamServer(t, stream(`{"reply":"Готово","document":null}`, "end_turn"))
	c := claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL, Effort: "low"})
	out, err := c.Generate(context.Background(), ai.Prompt{
		System: "s", Turns: []ai.Turn{{Role: ai.RoleUser, Text: "hi"}}, MaxTokens: 32000,
		Schema: &ai.Schema{Type: "object", Properties: map[string]ai.Schema{"reply": {Type: "string"}, "document": {Type: "string", Nullable: true}}, Required: []string{"reply"}},
	})
	require.NoError(t, err)
	require.Equal(t, `{"reply":"Готово","document":null}`, out.Text)
	require.False(t, out.Truncated)
	require.Equal(t, ai.Usage{InputTokens: 5, OutputTokens: 7}, out.Usage)
	body := got.body
	require.Equal(t, true, body["stream"])
	require.EqualValues(t, 32000, body["max_tokens"])
	format := body["output_config"].(map[string]any)["format"].(map[string]any)
	require.Equal(t, "json_schema", format["type"])
	schema := format["schema"].(map[string]any)
	require.Equal(t, false, schema["additionalProperties"])
	require.Equal(t, []any{"string", "null"}, schema["properties"].(map[string]any)["document"].(map[string]any)["type"])
}

func TestGenerateMarksTruncationAndRefusal(t *testing.T) {
	srv, _ := streamServer(t, stream(`{"reply":"Доку`, "max_tokens"))
	out, err := claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL}).Generate(context.Background(), ai.Prompt{Turns: []ai.Turn{{Role: ai.RoleUser, Text: "x"}}})
	require.NoError(t, err)
	require.True(t, out.Truncated)

	srv, _ = streamServer(t, stream("", "refusal"))
	_, err = claude.New(claude.Config{APIKey: "k", BaseURL: srv.URL}).Generate(context.Background(), ai.Prompt{Turns: []ai.Turn{{Role: ai.RoleUser, Text: "x"}}})
	require.ErrorIs(t, err, ai.ErrRefused)
}
