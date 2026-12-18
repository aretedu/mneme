package tools_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/internal/assistant/tools"
	"github.com/aretedu/mneme/kit/audit"
)

var user = uuid.NewV7()

type fakeCards struct {
	mu       sync.Mutex
	locked   bool
	stale    int
	doc      map[string]any
	version  string
	imported []string
	applied  []string
	deleted  []string
	split    map[string]int
}

func newFake() *fakeCards {
	return &fakeCards{version: `"v1"`, doc: map[string]any{
		"format": "mneme-deck", "version": 1, "deck": map[string]any{"name": "Words"},
		"cards": []any{
			map[string]any{"id": "c1", "question": "cat", "answer": "кіт"},
			map[string]any{"id": "c2", "question": "dog", "answer": "пес", "image": "f1"},
		},
	}}
}

func (f *fakeCards) ListDecks(context.Context, uuid.UUID) ([]tools.Deck, error) {
	return []tools.Deck{{ID: "d1", Name: "Words", Cards: 2, Locked: f.locked}}, nil
}

func (f *fakeCards) GetDocument(_ context.Context, u uuid.UUID, deckID string) (tools.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if u != user || deckID != "d1" {
		return tools.Document{}, &tools.RefusalError{Message: "deck not found"}
	}

	raw, _ := json.Marshal(f.doc)

	return tools.Document{DeckID: "d1", JSON: string(raw), Version: f.version, Locked: f.locked}, nil
}

func (f *fakeCards) Import(_ context.Context, _ uuid.UUID, raw, deckID, name string) (tools.Imported, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.imported = append(f.imported, deckID+"|"+name+"|"+raw)

	return tools.Imported{DeckID: "new", Cards: 1, Created: deckID == ""}, nil
}

func (f *fakeCards) Apply(_ context.Context, _ uuid.UUID, deckID, raw, version string, _ bool) (tools.Plan, tools.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.stale > 0 {
		f.stale--
		f.version = `"v2"`

		return tools.Plan{}, tools.Document{}, &tools.RefusalError{Message: "stale", Stale: true}
	}

	if version != f.version {
		return tools.Plan{}, tools.Document{}, &tools.RefusalError{Message: "stale", Stale: true}
	}

	f.applied = append(f.applied, raw)

	return tools.Plan{Updated: 1, Deleted: []tools.DeletedCard{}}, tools.Document{DeckID: deckID, Version: `"v3"`}, nil
}

func (f *fakeCards) DeleteDeck(_ context.Context, _ uuid.UUID, deckID string) (int, error) {
	f.deleted = append(f.deleted, deckID)
	return 2, nil
}

func (f *fakeCards) ListFolders(context.Context, uuid.UUID) ([]deckops.Folder, error) {
	return nil, nil
}

func (f *fakeCards) CreateFolder(_ context.Context, _ uuid.UUID, name, _ string) (deckops.Folder, error) {
	return deckops.Folder{ID: "f1", Path: name}, nil
}

func (f *fakeCards) MoveDeck(context.Context, uuid.UUID, string, string) (deckops.Folder, error) {
	return deckops.Folder{}, nil
}

func (f *fakeCards) SplitDeck(_ context.Context, _ uuid.UUID, deckID string, size int) ([]deckops.SplitPart, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.locked {
		return nil, &deckops.RefusalError{Message: "locked", Locked: true}
	}

	if f.split == nil {
		f.split = map[string]int{}
	}

	f.split[deckID] = size

	return []deckops.SplitPart{{ID: deckID, Name: "Words (1/2)", Cards: size}, {ID: "d2", Name: "Words (2/2)", Cards: 1}}, nil
}

type headers struct {
	base  http.RoundTripper
	scope string
}

func (h headers) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("X-User-ID", user.String())
	r.Header.Set("X-Agent-Scope", h.scope)
	r.Header.Set("X-Agent-Token", token.String())

	return h.base.RoundTrip(r)
}

var token = uuid.NewV7()

type toolEvents struct {
	mu     sync.Mutex
	actors []audit.Actor
	tools  []any
}

func (e *toolEvents) Record(ctx context.Context, _ uuid.UUID, _ string, _ audit.Subject, data map[string]any) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.actors = append(e.actors, audit.ActorFrom(ctx))
	e.tools = append(e.tools, data["tool"])
}

func connect(t *testing.T, cards tools.Cards, scope string) *mcp.ClientSession {
	t.Helper()

	return connectWith(t, cards, scope, nil)
}

func connectWith(t *testing.T, cards tools.Cards, scope string, events audit.Recorder) *mcp.ClientSession {
	t.Helper()
	module := tools.New(cards, tools.Options{Version: "test", UserHeader: "X-User-ID", ScopeHeader: "X-Agent-Scope", TokenHeader: "X-Agent-Token", Audit: events, Skill: "# guide", Schema: "{}", MaxBodyBytes: 1 << 20})
	mux := http.NewServeMux()
	module.Routes(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: headers{base: http.DefaultTransport, scope: scope}}}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	return session
}

func call(t *testing.T, s *mcp.ClientSession, name string, args any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	out := map[string]any{}

	if res.StructuredContent != nil {
		raw, _ := json.Marshal(res.StructuredContent)
		require.NoError(t, json.Unmarshal(raw, &out))
	}

	return res, out
}

func text(res *mcp.CallToolResult) string {
	var parts []string

	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}

	return strings.Join(parts, " ")
}

func toolNames(t *testing.T, s *mcp.ClientSession) []string {
	t.Helper()
	list, err := s.ListTools(context.Background(), nil)
	require.NoError(t, err)

	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}

	slices.Sort(names)

	return names
}

func TestReadOnlyConnectionsSeeOnlyReadTools(t *testing.T) {
	read := connect(t, newFake(), "read")
	require.Equal(t, []string{"get_deck", "get_deck_format", "list_decks"}, toolNames(t, read))

	write := connect(t, newFake(), "write")
	require.Equal(t, []string{"add_cards", "create_deck", "delete_cards", "delete_deck", "get_deck", "get_deck_format", "list_decks", "split_deck", "update_cards", "update_deck"}, toolNames(t, write))
}

func TestReadTools(t *testing.T) {
	s := connect(t, newFake(), "read")

	res, out := call(t, s, "list_decks", map[string]any{})
	require.False(t, res.IsError, text(res))
	require.Len(t, out["decks"], 1)

	res, out = call(t, s, "get_deck", map[string]any{"deck_id": "d1"})
	require.False(t, res.IsError, text(res))
	require.Equal(t, `"v1"`, out["version"])
	require.Equal(t, "Words", out["document"].(map[string]any)["deck"].(map[string]any)["name"])

	res, _ = call(t, s, "get_deck", map[string]any{"deck_id": "other"})
	require.True(t, res.IsError)
	require.Contains(t, text(res), "deck not found")

	resource, err := s.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "mneme://skill/SKILL.md"})
	require.NoError(t, err)
	require.Equal(t, "# guide", resource.Contents[0].Text)
}

func TestUpdateCardsPatchesAndRetriesOnce(t *testing.T) {
	fake := newFake()
	fake.stale = 1
	s := connect(t, fake, "write")

	res, out := call(t, s, "update_cards", map[string]any{"deck_id": "d1", "cards": []any{map[string]any{"id": "C2", "answer": "собака", "image": ""}}})

	require.False(t, res.IsError, text(res))
	require.Equal(t, `"v3"`, out["version"])
	require.Len(t, fake.applied, 1)

	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(fake.applied[0]), &doc))
	card := doc["cards"].([]any)[1].(map[string]any)
	require.Equal(t, "собака", card["answer"])
	require.NotContains(t, card, "image")
	require.Equal(t, "cat", doc["cards"].([]any)[0].(map[string]any)["question"])

	res, _ = call(t, s, "update_cards", map[string]any{"deck_id": "d1", "cards": []any{map[string]any{"id": "missing", "answer": "x"}}})
	require.True(t, res.IsError)
	require.Contains(t, text(res), "not in this deck")
}

func TestDeleteCards(t *testing.T) {
	fake := newFake()
	s := connect(t, fake, "write")

	res, _ := call(t, s, "delete_cards", map[string]any{"deck_id": "d1", "card_ids": []string{"c1"}})

	require.False(t, res.IsError, text(res))

	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(fake.applied[0]), &doc))
	require.Len(t, doc["cards"], 1)
}

func TestLockedDeckIsNotRewritten(t *testing.T) {
	fake := newFake()
	fake.locked = true
	s := connect(t, fake, "write")

	res, _ := call(t, s, "delete_cards", map[string]any{"deck_id": "d1", "card_ids": []string{"c1"}})

	require.True(t, res.IsError)
	require.Contains(t, text(res), "locked")
	require.Empty(t, fake.applied)
}

func TestCreateAndAddCards(t *testing.T) {
	fake := newFake()
	s := connect(t, fake, "write")

	res, out := call(t, s, "create_deck", map[string]any{"document": map[string]any{"format": "mneme-deck", "version": 1, "deck": map[string]any{"name": "New"}, "cards": []any{map[string]any{"question": "a", "answer": "b"}}}})
	require.False(t, res.IsError, text(res))
	require.Equal(t, "new", out["deck_id"])

	res, _ = call(t, s, "add_cards", map[string]any{"deck_id": "d1", "cards": []any{map[string]any{"id": "c1", "question": "x", "answer": "y"}}})
	require.False(t, res.IsError, text(res))
	require.Len(t, fake.imported, 2)
	require.True(t, strings.HasPrefix(fake.imported[1], "d1||"))
	require.NotContains(t, fake.imported[1], `"id"`)
}

func TestSplitDeck(t *testing.T) {
	fake := newFake()
	s := connect(t, fake, "write")

	res, out := call(t, s, "split_deck", map[string]any{"deck_id": "d1", "cards_per_deck": 20})

	require.False(t, res.IsError, text(res))
	require.Len(t, out["decks"], 2)
	require.Equal(t, 20, fake.split["d1"])

	res, _ = call(t, s, "split_deck", map[string]any{"deck_id": "d1", "cards_per_deck": 0})
	require.True(t, res.IsError)
	require.Contains(t, text(res), "cards_per_deck")
}

func TestDeleteDeck(t *testing.T) {
	fake := newFake()
	s := connect(t, fake, "write")

	res, out := call(t, s, "delete_deck", map[string]any{"deck_id": "d1"})

	require.False(t, res.IsError, text(res))
	require.Equal(t, true, out["deleted"])
	require.Equal(t, []string{"d1"}, fake.deleted)
}

func TestRequestsWithoutGatewayHeadersAreRejected(t *testing.T) {
	module := tools.New(newFake(), tools.Options{UserHeader: "X-User-ID", ScopeHeader: "X-Agent-Scope", MaxBodyBytes: 1 << 20})
	mux := http.NewServeMux()
	module.Routes(mux)

	for _, h := range []map[string]string{{}, {"X-User-ID": user.String()}, {"X-User-ID": "nope", "X-Agent-Scope": "write"}, {"X-User-ID": user.String(), "X-Agent-Scope": "admin"}} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", strings.NewReader(`{}`))
		for k, v := range h {
			req.Header.Set(k, v)
		}

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
}

func TestToolCallsAreAuditedAsTheToken(t *testing.T) {
	events := &toolEvents{}
	session := connectWith(t, newFake(), "read", events)
	call(t, session, "list_decks", map[string]any{})

	events.mu.Lock()
	defer events.mu.Unlock()
	require.Equal(t, []any{"list_decks"}, events.tools)
	require.Equal(t, audit.Actor{Type: audit.ActorAgent, ID: token.String()}, events.actors[0])
}
