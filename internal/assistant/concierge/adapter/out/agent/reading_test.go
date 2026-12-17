package agent

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOddReadingsFindsLettersThatAreNotUkrainian(t *testing.T) {
	for name, tc := range map[string]struct {
		cards   string
		message string
		want    []string
	}{
		"belarusian letter": {cards: `[{"question":"mal","answer":"лихо (маў)"}]`, want: []string{"(маў)"}},
		"square brackets":   {cards: `[{"question":"je","answer":"я [жё]"}]`, want: []string{"[жё]"}},
		"ukrainian only":    {cards: `[{"question":"mal","answer":"лихо (мау)"}]`},
		"a deck on such a language": {
			cards: `[{"question":"воўк (воўк)","answer":"вовк"}]`,
		},
		"the user typed them": {cards: `[{"question":"mal","answer":"лихо (маў)"}]`, message: "пиши через ў"},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, oddReadings(json.RawMessage(tc.cards), tc.message))
		})
	}
}
