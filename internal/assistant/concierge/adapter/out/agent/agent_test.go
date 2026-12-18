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
	split   map[string]int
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

func (f *fakeDecks) SplitDeck(_ context.Context, _ uuid.UUID, deckID string, size int) (deckops.Split, error) {
	if f.split == nil {
		f.split = map[string]int{}
	}

	f.split[deckID] = size

	return deckops.Split{Decks: []deckops.SplitPart{
		{ID: deckID, Name: "Слова (1/3)", Cards: size},
		{ID: "d2", Name: "Слова (2/3)", Cards: size},
		{ID: "d3", Name: "Слова (3/3)", Cards: 1},
	}}, nil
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
	res, err := a.Act(context.Background(), user, usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}, Page: domain.Page{DeckID: "d1"}})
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
	require.Len(t, model.Tasks[0].Tools, 13)
	require.NotContains(t, model.Tasks[0].System, "Use lookup")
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
		aitest.Step{Text: "Які саме картки видалити?"},
	)
	require.True(t, model.Results[0].IsError)
	require.Equal(t, usecase.ResultDone, res.Kind)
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

func TestReportIsKeptAndTheModelGoesOnToReply(t *testing.T) {
	res, model := act(t, &fakeDecks{},
		aitest.Step{Calls: []ai.ToolCall{call("report", `{"kind":"ui_bug","title":"Імпорт падає","summary":"JSON дає 500."}`)}},
		aitest.Step{Calls: []ai.ToolCall{
			call("report", `{"kind":"feedback","title":"Ще","summary":"Ще."}`),
			call("report", `{"kind":"other","title":"x","summary":"y"}`),
		}},
		aitest.Step{Text: "Передав команді."},
	)
	require.Equal(t, usecase.ResultDone, res.Kind)
	require.Equal(t, "Передав команді.", res.Text)
	require.Equal(t, []usecase.Writeup{{Kind: domain.ReportUIBug, Title: "Імпорт падає", Summary: "JSON дає 500."}}, res.Reports)
	require.False(t, model.Results[0].IsError)
	require.True(t, model.Results[1].IsError)
	require.True(t, model.Results[2].IsError)
}

type fakeWiki struct {
	queries []string
	entries []agent.Entry
	err     error
}

func (f *fakeWiki) Find(_ context.Context, query, lang string) ([]agent.Entry, error) {
	f.queries = append(f.queries, lang+":"+query)
	return f.entries, f.err
}

func TestLookupWrapsResultsAsDataAndCountsThem(t *testing.T) {
	wiki := &fakeWiki{entries: []agent.Entry{{Title: "Валерій Залужний", Summary: "український воєначальник"}}}
	steps := []aitest.Step{{Calls: []ai.ToolCall{call("lookup", `{"query":"Залужний","lang":"de"}`)}}}

	for range 6 {
		steps = append(steps, aitest.Step{Calls: []ai.ToolCall{call("lookup", `{"query":"Залужний","lang":"en"}`)}})
	}

	steps = append(steps, aitest.Step{Text: "Готово."})
	model := &aitest.Agent{Steps: steps}
	a := agent.New(model, &fakeDecks{}, "", 10).WithEncyclopedia(wiki)
	res, err := a.Act(context.Background(), user, usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}})
	require.NoError(t, err)
	require.Equal(t, "uk:Залужний", wiki.queries[0])
	require.Equal(t, "en:Залужний", wiki.queries[1])
	require.Len(t, wiki.queries, 6)
	require.Contains(t, model.Results[0].Content, "<<web-data ")
	require.Contains(t, model.Results[0].Content, "воєначальник")
	require.True(t, model.Results[6].IsError)
	require.Contains(t, res.Evidence[0], "воєначальник")
	require.Len(t, model.Tasks[0].Tools, 14)
	require.Contains(t, model.Tasks[0].System, "Use lookup")

	wiki.err = errors.New("down")
	model = &aitest.Agent{Steps: []aitest.Step{{Calls: []ai.ToolCall{call("lookup", `{"query":"x","lang":"uk"}`)}}, {Text: "ok"}}}
	_, err = agent.New(model, &fakeDecks{}, "", 8).WithEncyclopedia(wiki).Act(context.Background(), user, usecase.ActInput{Text: "x"})
	require.NoError(t, err)
	require.True(t, model.Results[0].IsError)
}

type fakeLearning struct {
	asked []string
	err   error
}

func (f *fakeLearning) Progress(_ context.Context, _ uuid.UUID, deckID, timezone string) (deckops.Progress, error) {
	f.asked = append(f.asked, deckID+"@"+timezone)
	if f.err != nil {
		return deckops.Progress{}, f.err
	}

	return deckops.Progress{Cards: 120, Due: 14, Hard: []deckops.HardCard{{Deck: "Слова", Question: "ubiquitous", Forgot: 4}}}, nil
}

func TestLearningStatsAreReadAsDataAndKeptAsEvidence(t *testing.T) {
	learning := &fakeLearning{}
	model := &aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("learning_stats", `{}`), call("learning_stats", `{"deck_id":"d1"}`)}}, {Text: "На сьогодні 14 карток."},
	}}
	in := usecase.ActInput{Text: "як мої успіхи?", Timezone: "Europe/Kyiv", History: []usecase.Turn{{Role: domain.RoleUser, Text: "як мої успіхи?"}}}
	res, err := agent.New(model, &fakeDecks{}, "", 8).WithLearning(learning).Act(context.Background(), user, in)
	require.NoError(t, err)
	require.Equal(t, usecase.ResultDone, res.Kind)
	require.Equal(t, []string{"@Europe/Kyiv", "d1@Europe/Kyiv"}, learning.asked)
	require.Contains(t, model.Results[0].Content, "<<deck-data ")
	require.Contains(t, model.Results[0].Content, `"due_now":14`)
	require.Contains(t, res.Evidence[0], "ubiquitous")
	require.Contains(t, model.Tasks[0].System, "learning_stats")
	require.Len(t, model.Tasks[0].Tools, 14)
}

func TestRephraseSendsTheProblemAndTheDraftAsData(t *testing.T) {
	model := &aitest.Agent{Steps: []aitest.Step{{Text: " Беріть 15 слів на день. "}}}
	text, err := agent.New(model, &fakeDecks{}, "", 8).Rephrase(context.Background(), usecase.RephraseInput{
		Message: "скільки?", Reply: "15, я нагадаю", Problem: "promises",
	})
	require.NoError(t, err)
	require.Equal(t, "Беріть 15 слів на день.", text)
	require.Empty(t, model.Tasks[0].Tools)
	require.Contains(t, model.Tasks[0].Turns[0].Text, `"draft":"15, я нагадаю"`)
	require.Contains(t, model.Tasks[0].Turns[0].Text, "was not done")
}

func TestFailedLearningStatsDoNotFailTheReply(t *testing.T) {
	for _, problem := range []error{errors.New("down"), &deckops.RefusalError{Message: "deck not found"}} {
		model := &aitest.Agent{Steps: []aitest.Step{{Calls: []ai.ToolCall{call("learning_stats", `{}`)}}, {Text: "Порада."}}}
		res, err := agent.New(model, &fakeDecks{}, "", 8).WithLearning(&fakeLearning{err: problem}).Act(context.Background(), user, usecase.ActInput{Text: "x"})
		require.NoError(t, err)
		require.True(t, model.Results[0].IsError)
		require.Equal(t, usecase.ResultDone, res.Kind)
		require.Equal(t, "Порада.", res.Text)
	}
}

func TestTheLastTurnCarriesPageErrorsAndHint(t *testing.T) {
	model := &aitest.Agent{Steps: []aitest.Step{{Text: "ok"}}}
	_, err := agent.New(model, &fakeDecks{}, "", 8).WithHelp("- Папки: кнопка «папка».").Act(context.Background(), user, usecase.ActInput{
		Text: "не працює", History: []usecase.Turn{{Role: domain.RoleUser, Text: "не працює"}},
		Page: domain.Page{Route: "/decks/d1", DeckID: "d1"}, Hint: "routes: ui_bug 0.80",
		ClientErrors: []domain.ClientError{{Method: "POST", Path: "/api/decks/:id/import", Status: 500}},
	})
	require.NoError(t, err)
	last := model.Tasks[0].Turns[0].Text
	require.Contains(t, last, "page /decks/d1 of deck d1")
	require.Contains(t, last, "POST /api/decks/:id/import → 500")
	require.Contains(t, last, "(classifier: routes: ui_bug 0.80)")
	require.Contains(t, model.Tasks[0].System, "кнопка «папка»")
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
	res, err := a.Act(context.Background(), user, usecase.ActInput{Text: "що в Словах?", History: history})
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

func TestADeckMadeInThisRunCanBeRefinedWithoutTheChecker(t *testing.T) {
	decks := &fakeDecks{}
	checker := &fakeChecker{allow: true}
	model := &aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("create_deck", `{"document":{"deck":{"name":"Військові"},"cards":[{"question":"q","answer":"a"}]}}`)}},
		{Calls: []ai.ToolCall{call("update_cards", `{"deck_id":"d2","cards":[{"id":"c1","question":"q","answer":"b"}]}`)}},
		{Calls: []ai.ToolCall{call("add_cards", `{"deck_id":"d1","cards":[{"question":"q","answer":"a"}]}`)}},
		{Text: "Готово."},
	}}
	_, err := agent.New(model, decks, "", 8).WithChecker(checker).Act(context.Background(), user, usecase.ActInput{
		Text: "військові", History: []usecase.Turn{{Role: domain.RoleUser, Text: "військові"}},
	})
	require.NoError(t, err)
	require.Len(t, checker.seen, 2)
	require.Contains(t, checker.seen[0].Call, "Створити новий набір «Військові»")
	require.Contains(t, checker.seen[1].Call, "Додати в набір")
}

func TestTheSystemPromptIsTheSameInEveryRunSoItIsCached(t *testing.T) {
	model := &aitest.Agent{Steps: []aitest.Step{{Text: "ok"}, {Text: "ok"}}}
	a := agent.New(model, &fakeDecks{}, "", 8)

	for range 2 {
		_, err := a.Act(context.Background(), user, usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}})
		require.NoError(t, err)
	}

	require.Equal(t, model.Tasks[0].System, model.Tasks[1].System)
	require.Contains(t, model.Tasks[0].System, "Give learning advice only when the user asks")
	require.Contains(t, model.Tasks[0].System, "Never take the initiative")
	require.Equal(t, model.Tasks[0].Tools, model.Tasks[1].Tools)
	require.NotEqual(t, model.Tasks[0].Turns, model.Tasks[1].Turns)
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

func TestSplitDeckIsAWriteWithAFact(t *testing.T) {
	decks := &fakeDecks{}
	checker := &fakeChecker{allow: true}
	a := agent.New(&aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("split_deck", `{"deck_id":"d1","cards_per_deck":20}`)}},
		{},
	}}, decks, "", 8).WithChecker(checker)

	res, err := a.Act(context.Background(), user, usecase.ActInput{Text: "x", History: []usecase.Turn{{Role: domain.RoleUser, Text: "x"}}})

	require.NoError(t, err)
	require.Equal(t, 20, decks.split["d1"])
	require.Equal(t, []usecase.Fact{{Kind: usecase.FactSplitDeck, Deck: "Слова", DeckID: "d1", Cards: 20, Parts: 3}}, res.Facts)
	require.Len(t, checker.seen, 1)
	require.Equal(t, "Розділити набір «Слова» на частини по 20 карток у нові набори.", checker.seen[0].Call)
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

func TestAnOddReadingIsSentBackOnceBeforeTheDeckIsSaved(t *testing.T) {
	decks := &fakeDecks{}
	odd := `{"document":{"deck":{"name":"Фрази"},"cards":[{"question":"mal","answer":"лихо (маў)"}]}}`
	fixed := `{"document":{"deck":{"name":"Фрази"},"cards":[{"question":"mal","answer":"лихо (мау)"}]}}`
	model := &aitest.Agent{Steps: []aitest.Step{
		{Calls: []ai.ToolCall{call("create_deck", odd)}},
		{Calls: []ai.ToolCall{call("create_deck", fixed)}},
		{},
	}}

	res, err := agent.New(model, decks, "", 12).Act(context.Background(), user, usecase.ActInput{Text: "португальські слова"})
	require.NoError(t, err)
	require.True(t, model.Results[0].IsError)
	require.Contains(t, model.Results[0].Content, "(маў)")
	require.False(t, model.Results[1].IsError)
	require.Len(t, res.Facts, 1)
	require.Empty(t, res.Blocked)
}
