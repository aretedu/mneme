package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/internal/cards/plugins"
	"github.com/aretedu/mneme/internal/cards/plugins/builtin"
)

func TestRichCard(t *testing.T) {
	reg, err := plugins.NewWith(builtin.Manifests(), nil)
	require.NoError(t, err)
	now := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
	front := content.Document{Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{
		{Type: content.NodeText, Text: "Столиця — "},
		{Type: content.NodePlugin, Plugin: "cloze", Version: 1, Params: content.Params{"answer": "Київ"}},
	}}}}
	back := content.Document{Blocks: []content.BlockNode{
		{Type: content.BlockPlugin, Plugin: "math", Version: 1, Params: content.Params{"latex": "E=mc^2"}},
	}}

	card, err := domain.NewRichCard(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), domain.Sides{Front: front, Back: back}, reg, now)

	require.NoError(t, err)
	require.Equal(t, "Столиця — Київ", card.Title)
	require.Equal(t, "$E=mc^2$", card.Content)
	require.Len(t, card.Back.Blocks, 1)

	_, err = domain.NewRichCard(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), domain.Sides{Front: front, Back: content.Document{Blocks: []content.BlockNode{{Type: content.BlockParagraph, Content: []content.Node{{Type: content.NodeText, Text: "   "}}}}}}, reg, now)
	require.ErrorContains(t, err, "back has nothing to show")

	_, err = domain.NewRichCard(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), domain.Sides{Front: front, Back: content.Document{Blocks: []content.BlockNode{{Type: content.BlockPlugin, Plugin: "math", Version: 1, Params: content.Params{"latex": `\href{x}{y}`}}}}}, reg, now)
	require.ErrorIs(t, err, domain.ErrInvalid)
	require.ErrorContains(t, err, "back: block 1")
}
