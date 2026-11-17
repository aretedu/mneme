package gemini_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/editor"
	"github.com/aretedu/mneme-assistant/internal/editor/gemini"
)

func client(t *testing.T, status int, body string, seen *map[string]any) *gemini.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1beta/models/gemini-test:generateContent", r.URL.Path)
		require.Equal(t, "secret-key", r.Header.Get("x-goog-api-key"))
		raw, _ := io.ReadAll(r.Body)
		if seen != nil {
			require.NoError(t, json.Unmarshal(raw, seen))
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return gemini.New(gemini.Config{Endpoint: server.URL, APIKey: "secret-key", Model: "gemini-test", Timeout: 5 * time.Second, MaxOutputTokens: 1000})
}

func candidate(text, finish string) string {
	raw, _ := json.Marshal(map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": text}}}, "finishReason": finish}}})
	return string(raw)
}

func TestGenerate(t *testing.T) {
	var seen map[string]any
	c := client(t, http.StatusOK, candidate(`{"reply":"Готово","document":"{\"cards\":[]}"}`, "STOP"), &seen)

	answer, err := c.Generate(context.Background(), "SYSTEM", []editor.Turn{{Role: editor.RoleUser, Text: "hi"}, {Role: editor.RoleModel, Text: "ok"}})

	require.NoError(t, err)
	require.Equal(t, editor.Answer{Reply: "Готово", Document: `{"cards":[]}`}, answer)
	require.Equal(t, "SYSTEM", seen["systemInstruction"].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"])
	require.Len(t, seen["contents"], 2)
	require.Equal(t, "application/json", seen["generationConfig"].(map[string]any)["responseMimeType"])
}

func TestGenerateWithoutDocument(t *testing.T) {
	c := client(t, http.StatusOK, candidate(`{"reply":"Це картка про кота","document":null}`, "STOP"), nil)

	answer, err := c.Generate(context.Background(), "s", []editor.Turn{{Role: editor.RoleUser, Text: "?"}})

	require.NoError(t, err)
	require.Empty(t, answer.Document)
}

func TestGenerateErrors(t *testing.T) {
	_, err := client(t, http.StatusTooManyRequests, `{}`, nil).Generate(context.Background(), "s", nil)
	require.ErrorIs(t, err, editor.ErrBusy)

	_, err = client(t, http.StatusOK, candidate("not json", "STOP"), nil).Generate(context.Background(), "s", nil)
	require.ErrorIs(t, err, editor.ErrModel)

	_, err = client(t, http.StatusOK, `{"promptFeedback":{"blockReason":"SAFETY"}}`, nil).Generate(context.Background(), "s", nil)
	require.ErrorIs(t, err, editor.ErrModel)

	_, err = client(t, http.StatusBadRequest, `{"error":{"message":"API key not valid"}}`, nil).Generate(context.Background(), "s", nil)
	require.ErrorContains(t, err, "gemini status 400")
	require.NotContains(t, err.Error(), "secret-key")

	answer, err := client(t, http.StatusOK, candidate(`{"reply":"`, "MAX_TOKENS"), nil).Generate(context.Background(), "s", nil)
	require.NoError(t, err)
	require.Empty(t, answer.Document)
}
