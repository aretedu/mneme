package editor_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-ai"
	"github.com/aretedu/mneme-ai/aitest"

	"github.com/aretedu/mneme-assistant/internal/editor"
)

func TestGeneratorModelMapsAnswerAndRoles(t *testing.T) {
	gen := &aitest.Generator{Respond: func(ai.Prompt) (ai.Generated, error) {
		return ai.Generated{Text: `{"reply":"Додав.","document":"{\"cards\":[]}"}`}, nil
	}}
	answer, err := editor.FromGenerator(gen, 100).Generate(context.Background(), "sys", []editor.Turn{{Role: editor.RoleUser, Text: "a"}, {Role: editor.RoleModel, Text: "b"}})
	require.NoError(t, err)
	require.Equal(t, "Додав.", answer.Reply)
	require.Equal(t, `{"cards":[]}`, answer.Document)
	p := gen.Received[0]
	require.Equal(t, ai.RoleAssistant, p.Turns[1].Role)
	require.Equal(t, 100, p.MaxTokens)
	require.Equal(t, []string{"reply", "document"}, p.Schema.Required)
}

func TestGeneratorModelMapsFailures(t *testing.T) {
	cases := map[string]struct {
		out  ai.Generated
		err  error
		want error
	}{
		"busy":     {err: ai.ErrBusy, want: editor.ErrBusy},
		"refused":  {err: ai.ErrRefused, want: editor.ErrModel},
		"not json": {out: ai.Generated{Text: "hello"}, want: editor.ErrModel},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			gen := &aitest.Generator{Respond: func(ai.Prompt) (ai.Generated, error) { return tc.out, tc.err }}
			_, err := editor.FromGenerator(gen, 10).Generate(context.Background(), "", nil)
			require.ErrorIs(t, err, tc.want)
		})
	}
	gen := &aitest.Generator{Respond: func(ai.Prompt) (ai.Generated, error) { return ai.Generated{Truncated: true}, nil }}
	answer, err := editor.FromGenerator(gen, 10).Generate(context.Background(), "", nil)
	require.NoError(t, err)
	require.Contains(t, answer.Reply, "завеликий")
}
