package help_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/help"
)

func TestCatalogIsComplete(t *testing.T) {
	b, err := help.Ukrainian()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(b.All()), 15)

	for _, a := range b.All() {
		require.LessOrEqual(t, len([]rune(a.Answer)), 420, a.ID)
		require.NotContains(t, a.Answer, "!", a.ID)
		got, ok := b.Get(a.ID)
		require.True(t, ok)
		require.Equal(t, a.Title, got.Title)
	}
}

func TestParseRejectsBrokenArticles(t *testing.T) {
	for _, raw := range []string{
		`[{"id":"a","title":"t","what":"w","examples":["x","y"]}]`,
		`[{"id":"a b","title":"t","what":"w","examples":["x","y"],"answer":"z"}]`,
		`[{"id":"a","title":"t","what":"w","examples":["x"],"answer":"z"}]`,
		`[{"id":"a","title":"t","what":"w","examples":["x","y"],"answer":"z"},{"id":"a","title":"t","what":"w","examples":["x","y"],"answer":"z"}]`,
	} {
		_, err := help.Parse([]byte(raw))
		require.Error(t, err, raw)
	}
}
