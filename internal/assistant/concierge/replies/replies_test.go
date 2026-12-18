package replies_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
)

var required = []string{
	"bug.escalated", "bug.escalated.heated", "edge.escalated", "edge.escalated.heated", "failed.escalated",
	"done.created_deck", "done.added_cards", "done.updated_cards", "done.deleted_cards", "done.deleted_deck", "done.created_folder", "done.moved_deck", "done.moved_deck_root", "done.split_deck", "done.read",
	"clarify.general", "confirm.delete_cards", "confirm.delete_deck",
	"action.cancelled", "action.expired", "locked", "agent.off", "agent.question", "agent.refused", "busy", "limit.daily",
	"feedback.taken", "guard.injection", "agent.unsure", "agent.stopped",
}

var robotic = []string{
	"дякуємо за", "дякую за ваш", "ми цінуємо", "як ші", "як штучний", "вибачте за незручності", "перепрошуємо за",
	"чудове питання", "звичайно!", "радий допомогти", "не соромтеся", "ваш запит", "ваше звернення", "!!",
}

var (
	slot         = regexp.MustCompile(`\{([a-z_]+)\}`)
	allowedSlots = map[string]bool{"deck": true, "cards": true, "cards_acc": true, "text": true, "answer": true, "count": true, "decks": true, "folder": true, "parts_acc": true}
)

func TestEveryRouteAndOutcomeHasHumanVariants(t *testing.T) {
	book, err := replies.Ukrainian()
	require.NoError(t, err)

	for _, key := range required {
		require.True(t, book.Has(key), key)
	}

	for _, key := range book.Keys() {
		variants := book.Variants(key)
		openings := map[string]bool{}

		for _, v := range variants {
			lower := strings.ToLower(v)
			for _, phrase := range robotic {
				require.NotContains(t, lower, phrase, "%s: %q", key, v)
			}

			require.LessOrEqual(t, len([]rune(v)), 160, "%s: %q is too long", key, v)
			require.LessOrEqual(t, strings.Count(v, "!"), 1, "%s: %q", key, v)

			for _, m := range slot.FindAllStringSubmatch(v, -1) {
				require.True(t, allowedSlots[m[1]], "%s: unknown slot %s", key, m[1])
			}

			first := strings.Fields(v)[0]
			if len(variants) > 1 {
				require.False(t, openings[first], "%s: two variants open with %q", key, first)
			}

			openings[first] = true
		}
	}
}

func TestRenderIsStableAndFillsSlots(t *testing.T) {
	book, err := replies.Ukrainian()
	require.NoError(t, err)
	vars := replies.Vars{"deck": "Дієслова", "cards": "3", "cards_acc": replies.CardsAccusative(3)}
	a := book.Render("done.added_cards", "msg-1", vars)
	require.Equal(t, a, book.Render("done.added_cards", "msg-1", vars))
	require.Contains(t, a, "Дієслова")
	require.NotContains(t, a, "{")

	seen := map[string]bool{}
	for _, seed := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		seen[book.Render("bug.escalated", seed, nil)] = true
	}

	require.Greater(t, len(seen), 1)
	require.Empty(t, book.Render("missing", "x", nil))
}

func TestCardsAccusative(t *testing.T) {
	for n, want := range map[int]string{1: "1 картку", 2: "2 картки", 4: "4 картки", 5: "5 карток", 11: "11 карток", 12: "12 карток", 21: "21 картку", 22: "22 картки", 25: "25 карток", 111: "111 карток"} {
		require.Equal(t, want, replies.CardsAccusative(n))
	}
}

func TestParseRejectsEmptyKeys(t *testing.T) {
	_, err := replies.Parse([]byte(`{"a":[]}`))
	require.Error(t, err)
}

func TestPickAvoidsRecentTexts(t *testing.T) {
	book, err := replies.Parse([]byte(`{"k":["один {x}","два {x}","три {x}"]}`))
	require.NoError(t, err)
	first := book.Pick("k", "seed", replies.Vars{"x": "a"}, nil)
	second := book.Pick("k", "seed", replies.Vars{"x": "a"}, []string{first})
	require.NotEqual(t, first, second)
	all := []string{"один a", "два a", "три a"}
	require.Contains(t, all, book.Pick("k", "seed", replies.Vars{"x": "a"}, all))
	require.True(t, book.Said("k", replies.Vars{"x": "a"}, "два a"))
	require.False(t, book.Said("k", replies.Vars{"x": "b"}, "два a"))
}

func TestDecksAccusative(t *testing.T) {
	require.Equal(t, "1 набір", replies.DecksAccusative(1))
	require.Equal(t, "3 набори", replies.DecksAccusative(3))
	require.Equal(t, "9 наборів", replies.DecksAccusative(9))
	require.Equal(t, "12 наборів", replies.DecksAccusative(12))
	require.Equal(t, "22 набори", replies.DecksAccusative(22))
}
