package mneme

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	reviewdomain "github.com/aretedu/mneme/internal/cards/review/domain"
	reviewusecase "github.com/aretedu/mneme/internal/cards/review/usecase"
)

func TestLearningProgressSumsDaysAndNamesDecks(t *testing.T) {
	words, verbs := uuid.New(), uuid.New()
	days := make([]reviewdomain.DayStats, progressDays)
	days[0].Reviews = 10
	days[progressDays-7].Reviews = 5
	days[progressDays-1] = reviewdomain.DayStats{Reviews: 3, NewCards: 2}

	got := learningProgress(reviewusecase.Progress{
		Decks: []reviewusecase.DeckProgress{{DeckID: words, Cards: 10, New: 4}, {DeckID: verbs, Cards: 5, Due: 3, Retired: 1}},
		Hard:  []reviewusecase.HardCard{{DeckID: verbs, Title: "go", Lapses: 4}},
		Stats: reviewusecase.Stats{Days: days, Today: days[progressDays-1], Retention: 0.876, HasRetention: true},
	}, []decksdomain.Deck{{ID: words, Name: "Слова"}, {ID: verbs, Name: "Дієслова"}})

	percent := 88
	require.Equal(t, deckops.Progress{
		Cards: 15, New: 4, Due: 3, Learned: 1, ReviewedToday: 3, NewToday: 2, Reviewed7: 8, Reviewed30: 18,
		ActiveDays30: 3, RecallPercent: &percent,
		Decks: []deckops.DeckProgress{{Deck: "Дієслова", Cards: 5, Due: 3, Learned: 1}, {Deck: "Слова", Cards: 10, New: 4}},
		Hard:  []deckops.HardCard{{Deck: "Дієслова", Question: "go", Forgot: 4}},
	}, got)
}

func TestLearningProgressListsTheBusiestDecksOnly(t *testing.T) {
	var p reviewusecase.Progress
	for i := range maxProgressDecks + 3 {
		p.Decks = append(p.Decks, reviewusecase.DeckProgress{DeckID: uuid.New(), Cards: 1, Due: i})
	}

	got := learningProgress(p, nil)
	require.Len(t, got.Decks, maxProgressDecks)
	require.Equal(t, 3, got.MoreDecks)
	require.Equal(t, maxProgressDecks+3, got.Cards)
	require.Equal(t, maxProgressDecks+2, got.Decks[0].Due)
	require.Nil(t, got.RecallPercent)
}

func TestLocationFallsBackToUTC(t *testing.T) {
	require.Equal(t, time.UTC, location(""))
	require.Equal(t, time.UTC, location("Nowhere/Town"))
	require.Equal(t, "Europe/Kyiv", location("Europe/Kyiv").String())
}
