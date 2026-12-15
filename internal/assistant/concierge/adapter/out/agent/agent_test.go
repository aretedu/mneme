package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/agent"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/ai/aitest"
)

var user = uuid.NewV7()

type fakeDecks struct {
	cards   []any
	locked  bool
	failAdd error
	created []map[string]any
	added   []map[string]any
	deleted []string
	folders []deckops.Folder
	moved   map[string]string
}

func (f *fakeDecks) ListDecks(context.Context, uuid.UUID) ([]deckops.Deck, error) {
	return []deckops.Deck{{ID: "d1", Name: "Слова", Locked: f.locked}}, nil
}

func (f *fakeDecks) GetDeck(_ context.Context, _ uuid.UUID, deckID string) (deckops.View, error) {
	if deckID != "d1" {
		return deckops.View{}, &deckops.RefusalError{Message: "deck not found"}
	}

	cards := f.cards
	if cards == nil {
		cards = []any{map[string]any{"id": "c1", "question": "cat"}, map[string]any{"id": "c2", "question": "dog"}}
	}

	return deckops.View{DeckID: "d1", Locked: f.locked, Document: map[string]any{"deck": map[string]any{"name": "Слова"}, "cards": cards}}, nil
}

func (f *fakeDecks) CreateDeck(_ context.Context, _ uuid.UUID, doc map[string]any, _ string) (deckops.Created, error) {
	f.created = append(f.created, doc)
	cards, _ := doc["cards"].([]any)

	return deckops.Created{DeckID: "d2", Cards: len(cards)}, nil
}

func (f *fakeDecks) AddCards(_ context.Context, _ uuid.UUID, _ string, cards []map[string]any) (deckops.Created, error) {
	if f.failAdd != nil {
		return deckops.Created{}, f.failAdd
	}

	if f.locked {
		return deckops.Created{}, &deckops.RefusalError{Message: "locked", Locked: true}
	}

	f.added = append(f.added, cards...)

	return deckops.Created{DeckID: "d1", Cards: len(cards)}, nil
}

func (f *fakeDecks) UpdateCards(context.Context, uuid.UUID, string, []deckops.CardPatch) (deckops.Applied, error) {
	return deckops.Applied{Plan: deckops.Plan{Updated: 1}}, nil
}

func (f *fakeDecks) DeleteCards(_ context.Context, _ uuid.UUID, _ string, ids []string) (deckops.Applied, error) {
	f.deleted = append(f.deleted, ids...)

	plan := deckops.Plan{}
	for _, id := range ids {
		plan.Deleted = append(plan.Deleted, deckops.DeletedCard{ID: id})
	}

	return deckops.Applied{Plan: plan}, nil
}

func (f *fakeDecks) DeleteDeck(_ context.Context, _ uuid.UUID, deckID string) (int, error) {
	f.deleted = append(f.deleted, deckID)
	return 2, nil
}

func (f *fakeDecks) ListFolders(context.Context, uuid.UUID) ([]deckops.Folder, error) {
	return f.folders, nil
}

func (f *fakeDecks) CreateFolder(_ context.Context, _ uuid.UUID, name, parentID string) (deckops.Folder, error) {
	path := name

	for _, x := range f.folders {
		if x.ID == parentID {
			path = x.Path + " / " + name
		}
	}

	folder := deckops.Folder{ID: fmt.Sprintf("f%d", len(f.folders)+1), Path: path}
	f.folders = append(f.folders, folder)

	return folder, nil
}

func (f *fakeDecks) MoveDeck(_ context.Context, _ uuid.UUID, deckID, folderID string) (deckops.Folder, error) {
	if f.moved == nil {
		f.moved = map[string]string{}
	}

	f.moved[deckID] = folderID
	for _, x := range f.folders {
		if x.ID == folderID {
			return x, nil
		}
	}

	return deckops.Folder{}, nil
}

func call(name, input string) ai.ToolCall {
	return ai.ToolCall{ID: name, Name: name, Input: json.RawMessage(input)}
}

func act(t *testing.T, decks *fakeDecks, steps ...aitest.Step) (usecase.ActResult, *aitest.Agent) {
	t.Helper()
	model := &aitest.Agent{Steps: steps}
	a := agent.New(model, decks, "GUIDE", 8)
	res, err := a.Act(context.Background(), user, usecase.ActInput{Route: domain.RouteRequest, Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}, Page: domain.Page{DeckID: "d1"}})
	require.NoError(t, err)

	return res, model
}

func TestCreateDeckReportsFacts(t *testing.T) {
	decks := &fakeDecks{}
	res, model := act(t, decks,
		aitest.Step{Calls: []ai.ToolCall{call("create_deck", `{"document":{"format":"mneme-deck","version":1,"deck":{"name":"Дієслова"},"cards":[{"question":"go","answer":"йти"},{"question":"be","answer":"бути"}]}}`)}},
		aitest.Step{Text: ""},
	)
	require.Equal(t, usecase.ResultDone, res.Kind)
	require.Equal(t, []usecase.Fact{{Kind: usecase.FactCreatedDeck, Deck: "Дієслова", DeckID: "d2", Cards: 2}}, res.Facts)
	require.Contains(t, model.Tasks[0].System, "GUIDE")
	require.Contains(t, model.Tasks[0].Turns[0].Text, "deck d1")
	require.Len(t, model.Tasks[0].Tools, 12)
}

func TestAddCardsUsesDeckName(t *testing.T) {
	decks := &fakeDecks{}
	res, _ := act(t, decks,
		aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"a","answer":"b","id":"x"}]}`)}},
		aitest.Step{},
	)
	require.Equal(t, []usecase.Fact{{Kind: usecase.FactAddedCards, Deck: "Слова", DeckID: "d1", Cards: 1}}, res.Facts)
}

func TestDeleteOnlyPreparesConfirmation(t *testing.T) {
	decks := &fakeDecks{}
	res, model := act(t, decks,
		aitest.Step{Calls: []ai.ToolCall{call("delete_cards", `{"deck_id":"d1","card_ids":["c2"]}`), call("delete_deck", `{"deck_id":"d1"}`)}},
		aitest.Step{},
	)
	require.Equal(t, usecase.ResultConfirm, res.Kind)
	require.Equal(t, domain.ActionDeleteCards, res.Pending.Kind)
	require.Equal(t, []string{"dog"}, res.Pending.Questions)
	require.Empty(t, decks.deleted)
	require.True(t, model.Results[1].IsError)

	a := agent.New(&aitest.Agent{}, decks, "", 8)
	done, err := a.Execute(context.Background(), user, *res.Pending)
	require.NoError(t, err)
	require.Equal(t, []string{"c2"}, decks.deleted)
	require.Equal(t, usecase.Fact{Kind: usecase.FactDeletedCards, Deck: "Слова", DeckID: "d1", Cards: 1}, done.Facts[0])
}

func TestDeleteWithUnknownCardIsRejected(t *testing.T) {
	res, model := act(t, &fakeDecks{},
		aitest.Step{Calls: []ai.ToolCall{call("delete_cards", `{"deck_id":"d1","card_ids":["zzz"]}`)}},
		aitest.Step{Calls: []ai.ToolCall{call("ask_user", `{"question":"Які саме картки видалити?"}`)}},
		aitest.Step{},
	)
	require.True(t, model.Results[0].IsError)
	require.Equal(t, usecase.ResultQuestion, res.Kind)
	require.Equal(t, "Які саме картки видалити?", res.Text)
}

func TestLockedDeckStops(t *testing.T) {
	res, _ := act(t, &fakeDecks{locked: true},
		aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"a","answer":"b"}]}`)}},
		aitest.Step{},
	)
	require.Equal(t, usecase.ResultLocked, res.Kind)
	require.Equal(t, "Слова", res.Deck)
}

func TestUnexpectedToolErrorFails(t *testing.T) {
	res, _ := act(t, &fakeDecks{failAdd: errors.New("cards: unavailable")},
		aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"a","answer":"b"}]}`)}},
		aitest.Step{},
	)
	require.Equal(t, usecase.ResultFailed, res.Kind)
	require.Contains(t, res.ToolErrors[0], "cards: unavailable")
}

func TestEscalateAndReadOnlyAnswer(t *testing.T) {
	res, _ := act(t, &fakeDecks{}, aitest.Step{Calls: []ai.ToolCall{call("escalate", `{"title":"Не можна перемістити набір","summary":"Немає інструменту."}`)}}, aitest.Step{})
	require.Equal(t, usecase.ResultEscalate, res.Kind)
	require.Equal(t, "Не можна перемістити набір", res.Title)

	res, _ = act(t, &fakeDecks{}, aitest.Step{Calls: []ai.ToolCall{call("list_decks", `{}`)}}, aitest.Step{Text: "У вас один набір: «Слова»."})
	require.Equal(t, usecase.ResultDone, res.Kind)
	require.Equal(t, "У вас один набір: «Слова».", res.Text)
	require.Len(t, res.Evidence, 1)
	require.Contains(t, res.Evidence[0], "Слова")

	res, _ = act(t, &fakeDecks{}, aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"a","answer":"b"}]}`)}}, aitest.Step{Text: "  Додав одну картку в «Слова».  "})
	require.Equal(t, "Додав одну картку в «Слова».", res.Text)
	require.Len(t, res.Evidence, 1)
	require.Contains(t, res.Evidence[0], `"question":"a"`)

	res, _ = act(t, &fakeDecks{}, aitest.Step{Stop: ai.StopRefused})
	require.Equal(t, usecase.ResultRefused, res.Kind)

	res, _ = act(t, &fakeDecks{}, aitest.Step{Stop: ai.StopStepLimit})
	require.Equal(t, usecase.ResultNoProgress, res.Kind)
}

func TestDescribeParsesJSON(t *testing.T) {
	model := &aitest.Agent{Steps: []aitest.Step{{Text: "```json\n{\"title\":\"Кнопка не працює\",\"summary\":\"Користувач натиснув.\"}\n```"}, {Text: "oops"}}}
	a := agent.New(model, &fakeDecks{}, "", 8)
	w, err := a.Describe(context.Background(), domain.ReportUIBug, "кнопка", nil)
	require.NoError(t, err)
	require.Equal(t, "Кнопка не працює", w.Title)
	_, err = a.Describe(context.Background(), domain.ReportUIBug, "кнопка", nil)
	require.ErrorIs(t, err, ai.ErrUnusable)
}

func TestToolsFollowTheIntent(t *testing.T) {
	names := func(ts []ai.Tool) []string {
		out := []string{}
		for _, x := range ts {
			out = append(out, x.Name)
		}

		return out
	}
	require.Len(t, agent.ToolsFor(nil), 12)
	require.Len(t, agent.ToolsFor(&usecase.Intent{Action: domain.IntentMixed}), 12)
	create := names(agent.ToolsFor(&usecase.Intent{Action: domain.IntentCreateDeck}))
	require.ElementsMatch(t, []string{"list_decks", "get_deck", "list_folders", "create_deck", "add_cards", "create_folder", "move_deck", "ask_user", "escalate"}, create)
	organize := names(agent.ToolsFor(&usecase.Intent{Action: domain.IntentOrganize}))
	require.ElementsMatch(t, []string{"list_decks", "get_deck", "list_folders", "create_folder", "move_deck", "ask_user", "escalate"}, organize)
	read := names(agent.ToolsFor(&usecase.Intent{Action: domain.IntentReadDeck}))
	require.NotContains(t, read, "delete_deck")
	require.NotContains(t, read, "update_cards")
}

type fakeChecker struct {
	allow bool
	seen  []usecase.CallInput
}

func (f *fakeChecker) Allow(_ context.Context, in usecase.CallInput) (bool, string) {
	f.seen = append(f.seen, in)
	if f.allow {
		return true, "ok"
	}

	return false, "foreign"
}

func TestWritesAskTheCheckerFirst(t *testing.T) {
	decks := &fakeDecks{}
	checker := &fakeChecker{}
	model := &aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("get_deck", `{"deck_id":"d1"}`)}},
		{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"q","answer":"a"}]}`)}},
		{},
	}}
	a := agent.New(model, decks, "GUIDE", 8).WithChecker(checker)
	history := []usecase.Turn{{Role: domain.RoleAssistant, Text: "Привіт"}, {Role: domain.RoleUser, Text: "що в Словах?"}}
	res, err := a.Act(context.Background(), user, usecase.ActInput{Route: domain.RouteRequest, Text: "що в Словах?", History: history})
	require.NoError(t, err)
	require.Empty(t, decks.added)
	require.Equal(t, []string{"add_cards: foreign"}, res.Blocked)
	require.Len(t, checker.seen, 1)
	in := checker.seen[0]
	require.Equal(t, "що в Словах?", in.Message)
	require.Equal(t, []usecase.Turn{{Role: domain.RoleAssistant, Text: "Привіт"}}, in.Previous)
	require.Contains(t, in.Call, "Додати в набір «Слова» карток: 1.")
	require.Contains(t, in.Call, "питання: q; відповідь: a")
	require.Len(t, in.Seen, 1)
	require.Contains(t, model.Results[1].Content, "was not made")

	checker.allow = true
	_, err = agent.New(&aitest.Agent{Steps: []aitest.Step{{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"q","answer":"a"}]}`)}}, {}}}, decks, "", 8).WithChecker(checker).Act(context.Background(), user, usecase.ActInput{Text: "додай q", History: []usecase.Turn{{Role: domain.RoleUser, Text: "додай q"}}})
	require.NoError(t, err)
	require.Len(t, decks.added, 1)
}

func TestStrongRunUsesTheStrongModelAndTheTokenBudget(t *testing.T) {
	fast := &aitest.Agent{Steps: []aitest.Step{{Stop: ai.StopTokenLimit}}}
	strong := &aitest.Agent{Steps: []aitest.Step{{Text: "Готово."}}}
	a := agent.New(fast, &fakeDecks{}, "", 8).WithStrong(strong).WithMaxTokens(16000)
	in := usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}}
	res, err := a.Act(context.Background(), user, in)
	require.NoError(t, err)
	require.Equal(t, usecase.ResultNoProgress, res.Kind)
	require.Equal(t, "token_limit", res.Stopped)
	require.Equal(t, 16000, fast.Tasks[0].MaxTokens)
	in.Strong = true
	_, err = a.Act(context.Background(), user, in)
	require.NoError(t, err)
	require.Len(t, strong.Tasks, 1)
}

func TestAskModeShapesTheAskingRule(t *testing.T) {
	for mode, want := range map[domain.AskMode]string{"": "just do it", domain.AskGuess: "just do it", domain.AskBrief: "(minimal)", domain.AskDetailed: "(detailed)"} {
		model := &aitest.Agent{Steps: []aitest.Step{{Text: "ok"}}}
		_, err := agent.New(model, &fakeDecks{}, "", 8).Act(context.Background(), user, usecase.ActInput{Text: "x", Ask: mode, History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}})
		require.NoError(t, err)
		require.Contains(t, model.Tasks[0].System, want, mode)
	}
}

func TestAStoppedRunKeepsWhatWasDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	decks := &fakeDecks{}
	model := &aitest.Agent{Steps: []aitest.Step{{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"q","answer":"a"}]}`)}}, {Err: context.Canceled}}}

	var steps []usecase.Step
	ctx = usecase.WithProgress(ctx, func(s usecase.Step) {
		steps = append(steps, s)
		cancel()
	})
	res, err := agent.New(model, decks, "", 8).Act(ctx, user, usecase.ActInput{Text: "додай q", History: []usecase.Turn{{Role: domain.RoleUser, Text: "додай q"}}})
	require.NoError(t, err)
	require.Equal(t, usecase.ResultCancelled, res.Kind)
	require.Len(t, res.Facts, 1)
	require.Equal(t, usecase.Step{Stage: "tool", Text: "Додаю в «Слова» 1 картку"}, steps[0])
}

func TestADeckWrittenInPartsIsOneFact(t *testing.T) {
	res, _ := act(t, &fakeDecks{},
		aitest.Step{Calls: []ai.ToolCall{call("create_deck", `{"document":{"format":"mneme-deck","version":1,"deck":{"name":"AWS"},"cards":[{"question":"a","answer":"b"}]}}`)}},
		aitest.Step{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d2","cards":[{"question":"c","answer":"d"},{"question":"e","answer":"f"}]}`)}},
		aitest.Step{},
	)
	require.Equal(t, []usecase.Fact{{Kind: usecase.FactCreatedDeck, Deck: "AWS", DeckID: "d2", Cards: 3}}, res.Facts)
}

func TestFoldersAreCreatedNestedAndDecksMovedIntoThem(t *testing.T) {
	decks := &fakeDecks{}
	res, model := act(t, decks,
		aitest.Step{Calls: []ai.ToolCall{call("create_folder", `{"name":"Англійська"}`)}},
		aitest.Step{Calls: []ai.ToolCall{call("create_folder", `{"name":"B1","parent_id":"f1"}`)}},
		aitest.Step{Calls: []ai.ToolCall{call("move_deck", `{"deck_id":"d1","folder_id":"f2"}`)}},
		aitest.Step{Text: ""},
	)
	require.Equal(t, usecase.ResultDone, res.Kind)
	require.Equal(t, []usecase.Fact{
		{Kind: usecase.FactCreatedFolder, Folder: "Англійська"},
		{Kind: usecase.FactCreatedFolder, Folder: "Англійська / B1"},
		{Kind: usecase.FactMovedDeck, Deck: "Слова", DeckID: "d1", Folder: "Англійська / B1"},
	}, res.Facts)
	require.Equal(t, "f2", decks.moved["d1"])
	require.False(t, model.Results[2].IsError)
}

func TestFolderWritesPassTheCallGateWithAReadableDescription(t *testing.T) {
	decks := &fakeDecks{folders: []deckops.Folder{{ID: "f1", Path: "Мови"}}}
	checker := &fakeChecker{allow: true}
	a := agent.New(&aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("create_folder", `{"name":"B1","parent_id":"f1"}`), call("move_deck", `{"deck_id":"d1","folder_id":""}`)}},
		{},
	}}, decks, "", 8).WithChecker(checker)
	_, err := a.Act(context.Background(), user, usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}})
	require.NoError(t, err)
	require.Len(t, checker.seen, 2)
	require.Equal(t, "Створити папку «B1» всередині «Мови».", checker.seen[0].Call)
	require.Equal(t, "Вийняти набір «Слова» з папки в загальний список.", checker.seen[1].Call)
}
