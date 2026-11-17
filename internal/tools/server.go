package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-assistant/internal/tools"

var calls = telemetry.Counter(instrumentation, "mneme.mcp.tool_calls", "{call}", "MCP tool calls by tool and outcome")

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Options struct {
	Version      string
	UserHeader   string
	ScopeHeader  string
	Instructions string
	Skill        string
	Schema       string
	MaxBodyBytes int64
}

type Module struct {
	cards   Cards
	opts    Options
	read    *mcp.Server
	write   *mcp.Server
	handler http.Handler
}

func New(cards Cards, opts Options) *Module {
	m := &Module{cards: cards, opts: opts}
	m.read = m.server(false)
	m.write = m.server(true)
	streamable := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		if r.Header.Get(opts.ScopeHeader) == "write" {
			return m.write
		}
		return m.read
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: opts.MaxBodyBytes, DisableLocalhostProtection: true})
	m.handler = m.guard(streamable)
	return m
}

func (m *Module) Routes(mux Router) {
	mux.Handle("/mcp", m.handler)
}

func (m *Module) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := uuid.Parse(r.Header.Get(m.opts.UserHeader)); err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.Header.Get(m.opts.ScopeHeader) {
		case "read", "write":
		default:
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (m *Module) server(write bool) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "mneme", Title: "mneme flashcards", Version: m.opts.Version}, &mcp.ServerOptions{Instructions: m.opts.Instructions})
	s.AddResource(&mcp.Resource{URI: "mneme://skill/SKILL.md", Name: "SKILL.md", Title: "How to write mneme decks", MIMEType: "text/markdown"}, m.text("mneme://skill/SKILL.md", "text/markdown", m.opts.Skill))
	s.AddResource(&mcp.Resource{URI: "mneme://skill/schema.json", Name: "schema.json", Title: "JSON Schema of the deck document", MIMEType: "application/schema+json"}, m.text("mneme://skill/schema.json", "application/schema+json", m.opts.Schema))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_decks",
		Title:       "List decks",
		Description: "List the user's flashcard decks with their ids, card counts, folders and whether the owner locked them against AI changes.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, track(m, "list_decks", m.listDecks))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_deck",
		Title:       "Read a deck",
		Description: "Read one deck as a mneme-deck JSON document. Every card has an id; keep ids when editing. Returns the version needed by update_deck.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, track(m, "get_deck", m.getDeck))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_deck_format",
		Title:       "Deck format guide",
		Description: "Return the guide for writing mneme-deck JSON documents: fields, limits, formulas, code, cloze gaps, voice and photos. Read it before creating or editing cards.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, track(m, "get_deck_format", m.format))
	if !write {
		return s
	}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_deck",
		Title:       "Create a deck",
		Description: "Create a new deck from a mneme-deck JSON document (format, version 1, deck, cards). Card ids are ignored. Image links are downloaded into the user's library.",
		Annotations: &mcp.ToolAnnotations{OpenWorldHint: new(true), DestructiveHint: new(false)},
	}, track(m, "create_deck", m.createDeck))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "add_cards",
		Title:       "Add cards",
		Description: "Append new cards to an existing deck. Each card is an object with question/front, answer/back and optional image, as in the deck format.",
		Annotations: &mcp.ToolAnnotations{OpenWorldHint: new(true), DestructiveHint: new(false)},
	}, track(m, "add_cards", m.addCards))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_cards",
		Title:       "Edit cards",
		Description: "Change fields of existing cards by id. Only the given fields change; set image to an empty string to remove a photo.",
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: new(true), DestructiveHint: new(false)},
	}, track(m, "update_cards", m.updateCards))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_cards",
		Title:       "Delete cards",
		Description: "Delete cards by id together with their review progress. Ask the user before deleting.",
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: new(false), DestructiveHint: new(true)},
	}, track(m, "delete_cards", m.deleteCards))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_deck",
		Title:       "Replace a deck document",
		Description: "Replace the whole deck with an edited document from get_deck. Cards whose id is missing are deleted with their progress. Use dry_run first to see the plan.",
		Annotations: &mcp.ToolAnnotations{OpenWorldHint: new(true), DestructiveHint: new(true)},
	}, track(m, "update_deck", m.updateDeck))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_deck",
		Title:       "Delete a deck",
		Description: "Delete a deck with all its cards, photos and review progress. Cannot be undone; ask the user first.",
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: new(false), DestructiveHint: new(true)},
	}, track(m, "delete_deck", m.deleteDeck))
	return s
}

func (m *Module) text(uri, mimeType, body string) mcp.ResourceHandler {
	return func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mimeType, Text: body}}}, nil
	}
}

type handler[In, Out any] func(ctx context.Context, user uuid.UUID, write bool, in In) (Out, error)

func track[In, Out any](m *Module, name string, h handler[In, Out]) mcp.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		var zero Out
		header := http.Header{}
		if extra := req.GetExtra(); extra != nil && extra.Header != nil {
			header = extra.Header
		}
		user, err := uuid.Parse(header.Get(m.opts.UserHeader))
		if err != nil {
			return nil, zero, errors.New("not signed in")
		}
		out, err := h(ctx, user, header.Get(m.opts.ScopeHeader) == "write", in)
		outcome := "ok"
		if refusal, ok := errors.AsType[*Refusal](err); ok {
			outcome = "refused"
			err = errors.New(refusal.Message)
		} else if errors.Is(err, ErrReadOnly) {
			outcome = "read_only"
		} else if err != nil {
			outcome = "error"
			slog.ErrorContext(ctx, "mcp tool failed", "tool", name, "err", err)
			err = errors.New("mneme could not complete the request; try again later")
		}
		calls.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.tool", name), attribute.String("mneme.outcome", outcome)))
		if err != nil {
			return nil, zero, err
		}
		return nil, out, nil
	}
}

type empty struct{}

type decksOutput struct {
	Decks []Deck `json:"decks"`
}

func (m *Module) listDecks(ctx context.Context, user uuid.UUID, _ bool, _ empty) (decksOutput, error) {
	decks, err := m.cards.ListDecks(ctx, user)
	if err != nil {
		return decksOutput{}, err
	}
	if decks == nil {
		decks = []Deck{}
	}
	return decksOutput{Decks: decks}, nil
}

type deckInput struct {
	DeckID string `json:"deck_id" jsonschema:"id of the deck from list_decks"`
}

type deckOutput struct {
	DeckID   string         `json:"deck_id"`
	Version  string         `json:"version" jsonschema:"pass to update_deck to make sure nobody changed the deck meanwhile"`
	Locked   bool           `json:"locked_against_ai" jsonschema:"when true every change is refused"`
	Document map[string]any `json:"document"`
}

func decodeDocument(raw string) (map[string]any, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("decode deck document: %w", err)
	}
	return doc, nil
}

func (m *Module) getDeck(ctx context.Context, user uuid.UUID, _ bool, in deckInput) (deckOutput, error) {
	doc, err := m.cards.GetDocument(ctx, user, strings.TrimSpace(in.DeckID))
	if err != nil {
		return deckOutput{}, err
	}
	body, err := decodeDocument(doc.JSON)
	if err != nil {
		return deckOutput{}, err
	}
	return deckOutput{DeckID: doc.DeckID, Version: doc.Version, Locked: doc.Locked, Document: body}, nil
}

type formatOutput struct {
	Guide  string `json:"guide"`
	Schema string `json:"schema"`
}

func (m *Module) format(context.Context, uuid.UUID, bool, empty) (formatOutput, error) {
	return formatOutput{Guide: m.opts.Skill, Schema: m.opts.Schema}, nil
}

type createInput struct {
	Document map[string]any `json:"document" jsonschema:"the mneme-deck JSON document: {format: mneme-deck, version: 1, deck: {name, description}, cards: [...]}"`
	Name     string         `json:"name,omitempty" jsonschema:"optional deck name that overrides deck.name"`
}

type createdOutput struct {
	DeckID string `json:"deck_id"`
	Cards  int    `json:"cards"`
}

func encode(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", &Refusal{Message: "the document is not valid JSON"}
	}
	return string(raw), nil
}

func (m *Module) createDeck(ctx context.Context, user uuid.UUID, write bool, in createInput) (createdOutput, error) {
	if !write {
		return createdOutput{}, ErrReadOnly
	}
	raw, err := encode(in.Document)
	if err != nil {
		return createdOutput{}, err
	}
	imported, err := m.cards.Import(ctx, user, raw, "", in.Name)
	if err != nil {
		return createdOutput{}, err
	}
	return createdOutput{DeckID: imported.DeckID, Cards: imported.Cards}, nil
}

type addInput struct {
	DeckID string           `json:"deck_id"`
	Cards  []map[string]any `json:"cards" jsonschema:"new cards: {question or front, answer or back, image}"`
}

func (m *Module) addCards(ctx context.Context, user uuid.UUID, write bool, in addInput) (createdOutput, error) {
	if !write {
		return createdOutput{}, ErrReadOnly
	}
	if len(in.Cards) == 0 {
		return createdOutput{}, &Refusal{Message: "give at least one card"}
	}
	for _, card := range in.Cards {
		delete(card, "id")
	}
	raw, err := encode(map[string]any{"format": "mneme-deck", "version": 1, "deck": map[string]any{"name": "cards"}, "cards": in.Cards})
	if err != nil {
		return createdOutput{}, err
	}
	imported, err := m.cards.Import(ctx, user, raw, strings.TrimSpace(in.DeckID), "")
	if err != nil {
		return createdOutput{}, err
	}
	return createdOutput{DeckID: imported.DeckID, Cards: imported.Cards}, nil
}

type cardPatch struct {
	ID       string         `json:"id"`
	Question *string        `json:"question,omitempty"`
	Answer   *string        `json:"answer,omitempty"`
	Front    map[string]any `json:"front,omitempty" jsonschema:"rich front side {blocks: [...]}, replaces question"`
	Back     map[string]any `json:"back,omitempty" jsonschema:"rich back side {blocks: [...]}, replaces answer"`
	Image    *string        `json:"image,omitempty" jsonschema:"library file id or https link; empty string removes the photo"`
}

type updateCardsInput struct {
	DeckID string      `json:"deck_id"`
	Cards  []cardPatch `json:"cards"`
}

type planOutput struct {
	Plan    Plan   `json:"plan"`
	Version string `json:"version,omitempty"`
}

func (m *Module) updateCards(ctx context.Context, user uuid.UUID, write bool, in updateCardsInput) (planOutput, error) {
	if !write {
		return planOutput{}, ErrReadOnly
	}
	if len(in.Cards) == 0 {
		return planOutput{}, &Refusal{Message: "give at least one card to change"}
	}
	patches := make(map[string]cardPatch, len(in.Cards))
	for _, p := range in.Cards {
		patches[strings.ToLower(strings.TrimSpace(p.ID))] = p
	}
	return m.rewrite(ctx, user, strings.TrimSpace(in.DeckID), func(cards []any) ([]any, error) {
		found := 0
		for _, item := range cards {
			card, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := card["id"].(string)
			patch, ok := patches[strings.ToLower(id)]
			if !ok {
				continue
			}
			found++
			if patch.Question != nil {
				card["question"] = *patch.Question
				delete(card, "front")
			}
			if patch.Answer != nil {
				card["answer"] = *patch.Answer
				delete(card, "back")
			}
			if patch.Front != nil {
				card["front"] = patch.Front
				delete(card, "question")
			}
			if patch.Back != nil {
				card["back"] = patch.Back
				delete(card, "answer")
			}
			if patch.Image != nil {
				if *patch.Image == "" {
					delete(card, "image")
				} else {
					card["image"] = *patch.Image
				}
			}
		}
		if found != len(patches) {
			return nil, &Refusal{Message: fmt.Sprintf("%d of the given card ids are not in this deck; call get_deck for the ids", len(patches)-found)}
		}
		return cards, nil
	})
}

type deleteCardsInput struct {
	DeckID  string   `json:"deck_id"`
	CardIDs []string `json:"card_ids"`
}

func (m *Module) deleteCards(ctx context.Context, user uuid.UUID, write bool, in deleteCardsInput) (planOutput, error) {
	if !write {
		return planOutput{}, ErrReadOnly
	}
	if len(in.CardIDs) == 0 {
		return planOutput{}, &Refusal{Message: "give at least one card id"}
	}
	remove := make(map[string]bool, len(in.CardIDs))
	for _, id := range in.CardIDs {
		remove[strings.ToLower(strings.TrimSpace(id))] = true
	}
	return m.rewrite(ctx, user, strings.TrimSpace(in.DeckID), func(cards []any) ([]any, error) {
		kept := make([]any, 0, len(cards))
		for _, item := range cards {
			card, _ := item.(map[string]any)
			id, _ := card["id"].(string)
			if !remove[strings.ToLower(id)] {
				kept = append(kept, item)
			}
		}
		if len(cards)-len(kept) != len(remove) {
			return nil, &Refusal{Message: "some of the given card ids are not in this deck; call get_deck for the ids"}
		}
		return kept, nil
	})
}

func (m *Module) rewrite(ctx context.Context, user uuid.UUID, deckID string, change func([]any) ([]any, error)) (planOutput, error) {
	for attempt := 0; ; attempt++ {
		doc, err := m.cards.GetDocument(ctx, user, deckID)
		if err != nil {
			return planOutput{}, err
		}
		if doc.Locked {
			return planOutput{}, &Refusal{Message: "the owner locked this deck against changes by AI; it can only be read"}
		}
		body, err := decodeDocument(doc.JSON)
		if err != nil {
			return planOutput{}, err
		}
		cards, _ := body["cards"].([]any)
		if body["cards"], err = change(cards); err != nil {
			return planOutput{}, err
		}
		raw, err := encode(body)
		if err != nil {
			return planOutput{}, err
		}
		plan, after, err := m.cards.Apply(ctx, user, deckID, raw, doc.Version, false)
		if refusal, ok := errors.AsType[*Refusal](err); ok && refusal.Stale && attempt == 0 {
			continue
		}
		if err != nil {
			return planOutput{}, err
		}
		return planOutput{Plan: plan, Version: after.Version}, nil
	}
}

type updateDeckInput struct {
	DeckID   string         `json:"deck_id"`
	Version  string         `json:"version" jsonschema:"version from get_deck"`
	Document map[string]any `json:"document" jsonschema:"the whole edited document; cards without their id are deleted"`
	DryRun   bool           `json:"dry_run,omitempty" jsonschema:"only return the plan without changing anything"`
}

func (m *Module) updateDeck(ctx context.Context, user uuid.UUID, write bool, in updateDeckInput) (planOutput, error) {
	if !write {
		return planOutput{}, ErrReadOnly
	}
	raw, err := encode(in.Document)
	if err != nil {
		return planOutput{}, err
	}
	plan, after, err := m.cards.Apply(ctx, user, strings.TrimSpace(in.DeckID), raw, in.Version, in.DryRun)
	if err != nil {
		return planOutput{}, err
	}
	return planOutput{Plan: plan, Version: after.Version}, nil
}

type deletedOutput struct {
	Deleted bool `json:"deleted"`
	Cards   int  `json:"cards"`
}

func (m *Module) deleteDeck(ctx context.Context, user uuid.UUID, write bool, in deckInput) (deletedOutput, error) {
	if !write {
		return deletedOutput{}, ErrReadOnly
	}
	cards, err := m.cards.DeleteDeck(ctx, user, strings.TrimSpace(in.DeckID))
	if err != nil {
		return deletedOutput{}, err
	}
	return deletedOutput{Deleted: true, Cards: cards}, nil
}
