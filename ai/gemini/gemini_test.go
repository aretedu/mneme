package gemini_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/ai"
	"github.com/aretedu/mneme-kit/ai/gemini"
)

func TestGenerateSendsSchemaAndRoles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1beta/models/gemini-2.5-flash:generateContent", r.URL.Path)
		require.Equal(t, "key", r.Header.Get("x-goog-api-key"))
		raw, _ := io.ReadAll(r.Body)

		var body map[string]any
		require.NoError(t, json.Unmarshal(raw, &body))
		contents := body["contents"].([]any)
		require.Equal(t, "model", contents[1].(map[string]any)["role"])
		cfg := body["generationConfig"].(map[string]any)
		require.Equal(t, "application/json", cfg["responseMimeType"])
		schema := cfg["responseSchema"].(map[string]any)
		require.Equal(t, "OBJECT", schema["type"])
		require.Equal(t, true, schema["properties"].(map[string]any)["document"].(map[string]any)["nullable"])
		_, _ = w.Write([]byte(`{"modelVersion":"gemini-2.5-flash-001","candidates":[{"content":{"parts":[{"text":"{\"reply\":\"ok\"}"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":11,"candidatesTokenCount":4,"thoughtsTokenCount":3}}`))
	}))
	defer srv.Close()
	out, err := gemini.New(gemini.Config{Endpoint: srv.URL, APIKey: "key"}).Generate(context.Background(), ai.Prompt{
		System: "s",
		Turns:  []ai.Turn{{Role: ai.RoleUser, Text: "a"}, {Role: ai.RoleAssistant, Text: "b"}},
		Schema: &ai.Schema{Type: "object", Properties: map[string]ai.Schema{"reply": {Type: "string"}, "document": {Type: "string", Nullable: true}}, Required: []string{"reply"}},
	})
	require.NoError(t, err)
	require.Equal(t, `{"reply":"ok"}`, out.Text)
	require.Equal(t, "gemini-2.5-flash-001", out.Model)
	require.Equal(t, ai.Usage{InputTokens: 11, OutputTokens: 7}, out.Usage)
	require.False(t, out.Truncated)
}

func TestGenerateMapsFailures(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		want   error
	}{
		"busy":    {http.StatusTooManyRequests, `{}`, ai.ErrBusy},
		"blocked": {http.StatusOK, `{"promptFeedback":{"blockReason":"SAFETY"}}`, ai.ErrRefused},
		"empty":   {http.StatusOK, `{"candidates":[]}`, ai.ErrUnusable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			_, err := gemini.New(gemini.Config{Endpoint: srv.URL, APIKey: "k"}).Generate(context.Background(), ai.Prompt{Turns: []ai.Turn{{Role: ai.RoleUser, Text: "x"}}})
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestGenerateMarksTruncation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"re"}]},"finishReason":"MAX_TOKENS"}]}`))
	}))
	defer srv.Close()
	out, err := gemini.New(gemini.Config{Endpoint: srv.URL, APIKey: "k"}).Generate(context.Background(), ai.Prompt{})
	require.NoError(t, err)
	require.True(t, out.Truncated)
}
