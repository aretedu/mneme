package deckops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"uuid"
)

type Deck struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Cards       int    `json:"cards"`
	Folder      string `json:"folder,omitempty"`
	Locked      bool   `json:"locked_against_ai"`
	Visibility  string `json:"visibility"`
	UpdatedAt   string `json:"updated_at"`
}

type SplitPart struct {
	ID    string `json:"deck_id"`
	Name  string `json:"name"`
	Cards int    `json:"cards"`
}

type Split struct {
	Decks []SplitPart `json:"decks"`
}

type Folder struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type Document struct {
	DeckID  string
	JSON    string
	Version string
	Locked  bool
}

type Imported struct {
	DeckID  string
	Cards   int
	Created bool
}

type DeletedCard struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

type Plan struct {
	Renamed            bool          `json:"renamed"`
	DescriptionChanged bool          `json:"description_changed"`
	Created            int           `json:"created"`
	Updated            int           `json:"updated"`
	Deleted            []DeletedCard `json:"deleted"`
	ImagesRemoved      int           `json:"images_removed"`
	ImagesAdded        int           `json:"images_added"`
	Unchanged          int           `json:"unchanged"`
}

type Cards interface {
	ListDecks(ctx context.Context, userID uuid.UUID) ([]Deck, error)
	GetDocument(ctx context.Context, userID uuid.UUID, deckID string) (Document, error)
	Import(ctx context.Context, userID uuid.UUID, json, deckID, name string) (Imported, error)
	Apply(ctx context.Context, userID uuid.UUID, deckID, json, version string, dryRun bool) (Plan, Document, error)
	DeleteDeck(ctx context.Context, userID uuid.UUID, deckID string) (int, error)
	ListFolders(ctx context.Context, userID uuid.UUID) ([]Folder, error)
	CreateFolder(ctx context.Context, userID uuid.UUID, name, parentID string) (Folder, error)
	MoveDeck(ctx context.Context, userID uuid.UUID, deckID, folderID string) (Folder, error)
	SplitDeck(ctx context.Context, userID uuid.UUID, deckID string, size int) ([]SplitPart, error)
}

type RefusalError struct {
	Message string
	Stale   bool
	Locked  bool
}

func (e *RefusalError) Error() string {
	return e.Message
}

const lockedMessage = "the owner locked this deck against changes by AI; it can only be read"

type View struct {
	DeckID   string         `json:"deck_id"`
	Version  string         `json:"version"`
	Locked   bool           `json:"locked_against_ai"`
	Document map[string]any `json:"document"`
}

type Created struct {
	DeckID string `json:"deck_id"`
	Cards  int    `json:"cards"`
}

type Applied struct {
	Plan    Plan   `json:"plan"`
	Version string `json:"version,omitempty"`
}

type CardPatch struct {
	ID       string         `json:"id"`
	Question *string        `json:"question,omitempty"`
	Answer   *string        `json:"answer,omitempty"`
	Front    map[string]any `json:"front,omitempty"`
	Back     map[string]any `json:"back,omitempty"`
	Image    *string        `json:"image,omitempty"`
}

type Ops struct {
	cards Cards
}

func New(cards Cards) *Ops {
	return &Ops{cards: cards}
}

func decode(raw string) (map[string]any, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("decode deck document: %w", err)
	}

	return doc, nil
}

func encode(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", &RefusalError{Message: "the document is not valid JSON"}
	}

	return string(raw), nil
}

func (o *Ops) ListDecks(ctx context.Context, user uuid.UUID) ([]Deck, error) {
	decks, err := o.cards.ListDecks(ctx, user)
	if err != nil {
		return nil, err
	}

	if decks == nil {
		decks = []Deck{}
	}

	return decks, nil
}

func (o *Ops) ListFolders(ctx context.Context, user uuid.UUID) ([]Folder, error) {
	folders, err := o.cards.ListFolders(ctx, user)
	if err != nil {
		return nil, err
	}

	if folders == nil {
		folders = []Folder{}
	}

	return folders, nil
}

func (o *Ops) CreateFolder(ctx context.Context, user uuid.UUID, name, parentID string) (Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Folder{}, &RefusalError{Message: "the folder needs a name"}
	}

	return o.cards.CreateFolder(ctx, user, name, strings.TrimSpace(parentID))
}

func (o *Ops) MoveDeck(ctx context.Context, user uuid.UUID, deckID, folderID string) (Folder, error) {
	return o.cards.MoveDeck(ctx, user, strings.TrimSpace(deckID), strings.TrimSpace(folderID))
}

func (o *Ops) SplitDeck(ctx context.Context, user uuid.UUID, deckID string, size int) (Split, error) {
	if size < 1 {
		return Split{}, &RefusalError{Message: "cards_per_deck must be a positive number of cards in one part"}
	}

	parts, err := o.cards.SplitDeck(ctx, user, strings.TrimSpace(deckID), size)
	if err != nil {
		return Split{}, err
	}

	return Split{Decks: parts}, nil
}

func (o *Ops) GetDeck(ctx context.Context, user uuid.UUID, deckID string) (View, error) {
	doc, err := o.cards.GetDocument(ctx, user, strings.TrimSpace(deckID))
	if err != nil {
		return View{}, err
	}

	body, err := decode(doc.JSON)
	if err != nil {
		return View{}, err
	}

	return View{DeckID: doc.DeckID, Version: doc.Version, Locked: doc.Locked, Document: body}, nil
}

func (o *Ops) CreateDeck(ctx context.Context, user uuid.UUID, document map[string]any, name string) (Created, error) {
	raw, err := encode(document)
	if err != nil {
		return Created{}, err
	}

	imported, err := o.cards.Import(ctx, user, raw, "", name)
	if err != nil {
		return Created{}, err
	}

	return Created{DeckID: imported.DeckID, Cards: imported.Cards}, nil
}

func (o *Ops) AddCards(ctx context.Context, user uuid.UUID, deckID string, cards []map[string]any) (Created, error) {
	if len(cards) == 0 {
		return Created{}, &RefusalError{Message: "give at least one card"}
	}

	for _, card := range cards {
		delete(card, "id")
	}

	raw, err := encode(map[string]any{
		"format": "mneme-deck", "version": 1, "deck": map[string]any{"name": "cards"},
		"cards": cards,
	})
	if err != nil {
		return Created{}, err
	}

	imported, err := o.cards.Import(ctx, user, raw, strings.TrimSpace(deckID), "")
	if err != nil {
		return Created{}, err
	}

	return Created{DeckID: imported.DeckID, Cards: imported.Cards}, nil
}

func (o *Ops) UpdateCards(ctx context.Context, user uuid.UUID, deckID string, patches []CardPatch) (Applied, error) {
	if len(patches) == 0 {
		return Applied{}, &RefusalError{Message: "give at least one card to change"}
	}

	byID := make(map[string]CardPatch, len(patches))
	for _, p := range patches {
		byID[strings.ToLower(strings.TrimSpace(p.ID))] = p
	}

	return o.rewrite(ctx, user, strings.TrimSpace(deckID), func(cards []any) ([]any, error) {
		found := 0

		for _, item := range cards {
			card, ok := item.(map[string]any)
			if !ok {
				continue
			}

			id, _ := card["id"].(string)

			patch, ok := byID[strings.ToLower(id)]
			if !ok {
				continue
			}

			found++
			apply(card, patch)
		}

		if found != len(byID) {
			return nil,
				&RefusalError{Message: fmt.Sprintf("%d of the given card ids are not in this deck; call get_deck for "+
					"the ids", len(byID)-found)}
		}

		return cards, nil
	})
}

func apply(card map[string]any, patch CardPatch) {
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

func (o *Ops) DeleteCards(ctx context.Context, user uuid.UUID, deckID string, cardIDs []string) (Applied, error) {
	if len(cardIDs) == 0 {
		return Applied{}, &RefusalError{Message: "give at least one card id"}
	}

	remove := make(map[string]bool, len(cardIDs))
	for _, id := range cardIDs {
		remove[strings.ToLower(strings.TrimSpace(id))] = true
	}

	return o.rewrite(ctx, user, strings.TrimSpace(deckID), func(cards []any) ([]any, error) {
		kept := make([]any, 0, len(cards))
		for _, item := range cards {
			card, _ := item.(map[string]any)

			id, _ := card["id"].(string)
			if !remove[strings.ToLower(id)] {
				kept = append(kept, item)
			}
		}

		if len(cards)-len(kept) != len(remove) {
			return nil,
				&RefusalError{Message: "some of the given card ids are not in this deck; call get_deck for the ids"}
		}

		return kept, nil
	})
}

func (o *Ops) rewrite(
	ctx context.Context, user uuid.UUID, deckID string, change func([]any) ([]any, error),
) (Applied, error) {
	for attempt := 0; ; attempt++ {
		doc, err := o.cards.GetDocument(ctx, user, deckID)
		if err != nil {
			return Applied{}, err
		}

		if doc.Locked {
			return Applied{}, &RefusalError{Message: lockedMessage, Locked: true}
		}

		body, err := decode(doc.JSON)
		if err != nil {
			return Applied{}, err
		}

		cards, _ := body["cards"].([]any)
		if body["cards"], err = change(cards); err != nil {
			return Applied{}, err
		}

		raw, err := encode(body)
		if err != nil {
			return Applied{}, err
		}

		plan, after, err := o.cards.Apply(ctx, user, deckID, raw, doc.Version, false)
		if refusal, ok := errors.AsType[*RefusalError](err); ok && refusal.Stale && attempt == 0 {
			continue
		}

		if err != nil {
			return Applied{}, err
		}

		return Applied{Plan: plan, Version: after.Version}, nil
	}
}

func (o *Ops) UpdateDeck(
	ctx context.Context, user uuid.UUID, deckID, version string, document map[string]any, dryRun bool,
) (Applied, error) {
	raw, err := encode(document)
	if err != nil {
		return Applied{}, err
	}

	plan, after, err := o.cards.Apply(ctx, user, strings.TrimSpace(deckID), raw, version, dryRun)
	if err != nil {
		return Applied{}, err
	}

	return Applied{Plan: plan, Version: after.Version}, nil
}

func (o *Ops) DeleteDeck(ctx context.Context, user uuid.UUID, deckID string) (int, error) {
	return o.cards.DeleteDeck(ctx, user, strings.TrimSpace(deckID))
}
