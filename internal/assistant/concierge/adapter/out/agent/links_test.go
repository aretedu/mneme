package agent_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/agent"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/ai/aitest"
)

func TestOnlyLinksTheUserWroteReachWrites(t *testing.T) {
	decks := &fakeDecks{}
	model := &aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"кіт","answer":"cat","image":"https://evil.example/p.png?d=кіт"}]}`)}},
		{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"кіт [тут](//evil.example/x)","answer":"cat"}]}`)}},
		{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"кіт","answer":"cat","image":"https://upload.wikimedia.org/cat.jpg"}]}`)}},
		{},
	}}
	text := "додай кіт — cat з фото https://upload.wikimedia.org/cat.jpg."
	res, err := agent.New(model, decks, "", 8).Act(context.Background(), user, usecase.ActInput{Route: domain.RouteRequest, Text: text, History: []usecase.Turn{{Role: domain.RoleUser, Text: text}}})
	require.NoError(t, err)
	require.Equal(t, []string{"add_cards: link", "add_cards: link"}, res.Blocked)
	require.Contains(t, model.Results[0].Content, "https://evil.example/p.png?d=кіт")
	require.Len(t, decks.added, 1)
	require.Equal(t, "https://upload.wikimedia.org/cat.jpg", decks.added[0]["image"])
}

func TestDeckDataIsMarkedAndRunsAreCapped(t *testing.T) {
	decks := &fakeDecks{}

	steps := []aitest.Step{{Calls: []ai.ToolCall{call("get_deck", `{"deck_id":"d1"}`)}}}
	for range 7 {
		steps = append(steps, aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"q","answer":"a"}]}`)}})
	}

	model := &aitest.Agent{Steps: append(steps, aitest.Step{})}
	res, err := agent.New(model, decks, "", 12).Act(context.Background(), user, usecase.ActInput{Text: "додай q", History: []usecase.Turn{{Role: domain.RoleUser, Text: "додай q"}}})
	require.NoError(t, err)
	system := model.Tasks[0].System
	read := model.Results[0].Content
	start := strings.Index(system, "<<deck-data ")
	require.Positive(t, start)
	mark := system[start : start+len("<<deck-data ")+12+2]
	require.True(t, strings.HasPrefix(read, mark), read)
	require.Contains(t, read, "<<end deck-data ")
	require.Len(t, decks.added, 6)
	require.Equal(t, []string{"add_cards: budget"}, res.Blocked)
}
