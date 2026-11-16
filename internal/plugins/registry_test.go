package plugins_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/plugins"
	"github.com/aretedu/mneme-cards/internal/plugins/builtin"
	"github.com/aretedu/mneme-cards/internal/plugins/domain"
)

func registry(t *testing.T) *plugins.Module {
	t.Helper()
	m, err := plugins.NewWith(builtin.Manifests(), nil)
	require.NoError(t, err)
	return m
}

func TestBuiltins(t *testing.T) {
	m := registry(t)

	ids := []string{}
	for _, p := range m.List() {
		ids = append(ids, p.ID)
		require.True(t, p.Builtin)
		require.Equal(t, "mneme", p.Author)
	}
	require.Equal(t, []string{"math", "code", "cloze", "voice"}, ids)
	raw, err := json.Marshal(m.List())
	require.NoError(t, err)
	require.NotContains(t, string(raw), "Hooks")
}

func TestCheckParams(t *testing.T) {
	m := registry(t)
	tests := []struct {
		name      string
		plugin    string
		placement content.Placement
		params    content.Params
		want      content.Params
		err       string
	}{
		{"math inline", "math", content.Inline, content.Params{"latex": "  x^2 "}, content.Params{"latex": "x^2"}, ""},
		{"math needs latex", "math", content.Block, content.Params{}, nil, "latex is required"},
		{"math forbids href", "math", content.Inline, content.Params{"latex": `\href{javascript:alert(1)}{x}`}, nil, `\href is not allowed`},
		{"math forbids macros", "math", content.Inline, content.Params{"latex": `\def\x{1}`}, nil, `\def is not allowed`},
		{"code default language", "code", content.Block, content.Params{"code": "  fmt.Println()\n"}, content.Params{"code": "  fmt.Println()\n", "language": "plain"}, ""},
		{"code not inline", "code", content.Inline, content.Params{"code": "x"}, nil, "cannot be used inside a paragraph"},
		{"code language enum", "code", content.Block, content.Params{"code": "x", "language": "cobol"}, nil, "must be one of"},
		{"cloze", "cloze", content.Inline, content.Params{"answer": "Київ", "hint": ""}, content.Params{"answer": "Київ"}, ""},
		{"cloze one line", "cloze", content.Inline, content.Params{"answer": "a\nb"}, nil, "must be one line"},
		{"voice ref", "voice", content.Block, content.Params{"voice": "voice:uk-lada"}, content.Params{"voice": "voice:uk-lada", "autoplay": false}, ""},
		{"voice bad ref", "voice", content.Block, content.Params{"voice": "javascript:x"}, nil, "wrong format"},
		{"unknown param", "cloze", content.Inline, content.Params{"answer": "a", "onclick": "x"}, nil, `unknown parameter "onclick"`},
		{"wrong type", "voice", content.Block, content.Params{"autoplay": "yes"}, nil, "must be true or false"},
		{"unknown plugin", "iframe", content.Block, content.Params{}, nil, "not available"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := m.Check(tc.plugin, 1, tc.placement, tc.params)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
	_, err := m.Check("math", 2, content.Inline, content.Params{"latex": "x"})
	require.ErrorContains(t, err, "v2 is not available")
}

func TestDocumentWithPlugins(t *testing.T) {
	m := registry(t)
	doc := content.Document{Blocks: []content.BlockNode{
		{Type: content.BlockParagraph, Content: []content.Node{
			{Type: content.NodeText, Text: "  Площа круга: "},
			{Type: content.NodePlugin, Plugin: "math", Version: 1, Params: content.Params{"latex": `\pi r^2`, "speak": "пі ер квадрат"}},
			{Type: content.NodeText, Text: ", столиця — "},
			{Type: content.NodeText, Text: ""},
			{Type: content.NodePlugin, Plugin: "cloze", Version: 1, Params: content.Params{"answer": "Київ"}},
			{Type: content.NodeText, Text: "  "},
		}},
		{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodeText, Text: "   "}}},
		{Type: content.BlockPlugin, Plugin: "code", Version: 1, Params: content.Params{"code": "x := 1", "language": "go"}},
		{Type: content.BlockPlugin, Plugin: "voice", Version: 1, Params: content.Params{"voice": "voice:uk-mykyta"}},
	}}

	out, err := content.Normalize(doc, m, content.DefaultLimits())

	require.NoError(t, err)
	require.Len(t, out.Blocks, 3)
	require.Equal(t, "Площа круга: ", out.Blocks[0].Content[0].Text)
	require.Len(t, out.Blocks[0].Content, 4)
	require.Equal(t, "Площа круга: $\\pi r^2$, столиця — Київ\nx := 1", content.Plain(out, m))
	text, voice := content.Spoken(out, m)
	require.Equal(t, "Площа круга: пі ер квадрат, столиця — Київ", text)
	require.Equal(t, "voice:uk-mykyta", voice)
	require.False(t, content.IsPlain(out))
	require.Equal(t, map[string]bool{"math": true, "cloze": true, "code": true, "voice": true}, content.Uses(out))
}

func TestDocumentRejects(t *testing.T) {
	m := registry(t)
	limits := content.DefaultLimits()
	limits.MaxBlocks = 2
	limits.MaxTextRunes = 10
	tests := map[string]content.Document{
		"block type":       {Blocks: []content.BlockNode{{Type: "html"}}},
		"node type":        {Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: "img"}}}}},
		"inline plugin":    {Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodePlugin, Plugin: "code", Version: 1, Params: content.Params{"code": "x"}}}}}},
		"too many blocks":  {Blocks: []content.BlockNode{{Type: content.BlockParagraph}, {Type: content.BlockParagraph}, {Type: content.BlockParagraph}}},
		"too much text":    {Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodeText, Text: "0123456789x"}}}}},
		"nul":              {Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodeText, Text: "a\x00"}}}}},
		"text with plugin": {Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodeText, Text: "a", Plugin: "math"}}}}},
		"block content":    {Blocks: []content.BlockNode{{Type: content.BlockPlugin, Plugin: "code", Version: 1, Params: content.Params{"code": "x"}, Content: []content.Node{{Type: content.NodeText, Text: "a"}}}}},
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := content.Normalize(doc, m, limits)

			require.ErrorIs(t, err, content.ErrInvalid)
		})
	}
}

func TestFromText(t *testing.T) {
	doc := content.FromText("перший рядок\n\n  другий  \r\n")

	require.Len(t, doc.Blocks, 2)
	require.True(t, content.IsPlain(doc))
	m := registry(t)
	require.Equal(t, "перший рядок\n  другий", content.Plain(doc, m))
	require.Empty(t, content.FromText(" \n ").Blocks)
}

func TestManifestValidation(t *testing.T) {
	_, err := plugins.NewWith([]domain.Manifest{{ID: "X", Version: 0}}, nil)
	require.Error(t, err)
	ok := domain.Manifest{ID: "dup", Version: 1, Placements: []content.Placement{content.Block}}
	_, err = plugins.NewWith([]domain.Manifest{ok, ok}, nil)
	require.ErrorContains(t, err, "twice")
}

type memoryStore struct {
	choices map[string]bool
}

func (m *memoryStore) Choices(context.Context, uuid.UUID) (map[string]bool, error) {
	return m.choices, nil
}

func (m *memoryStore) Set(_ context.Context, _ uuid.UUID, id string, installed bool, _ time.Time) error {
	m.choices[id] = installed
	return nil
}

func (m *memoryStore) DeleteUser(context.Context, uuid.UUID) error {
	clear(m.choices)
	return nil
}

func TestInstalls(t *testing.T) {
	store := &memoryStore{choices: map[string]bool{}}
	m, err := plugins.NewWith(builtin.Manifests(), store)
	require.NoError(t, err)
	ctx := context.Background()
	user := uuid.NewV7()

	listed, err := m.Listing(ctx, user, "")
	require.NoError(t, err)
	for _, l := range listed {
		require.True(t, l.Installed, l.Manifest.ID)
	}

	require.NoError(t, m.SetInstalled(ctx, user, "code", false))
	require.ErrorIs(t, m.SetInstalled(ctx, user, "iframe", true), plugins.ErrUnknown)
	listed, err = m.Listing(ctx, user, "КОД")
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.False(t, listed[0].Installed)

	listed, err = m.Listing(ctx, user, "формула")
	require.NoError(t, err)
	require.Equal(t, "math", listed[0].Manifest.ID)
}
