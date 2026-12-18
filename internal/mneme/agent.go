package mneme

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/internal/cards"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	transferusecase "github.com/aretedu/mneme/internal/cards/transfer/usecase"
)

const (
	lockedMessage   = "the owner locked this deck against changes by AI; it can only be read"
	notFoundMessage = "deck not found; call list_decks to see the user's decks"
	noFolderMessage = "folder not found; call list_folders to see the user's folders"
	staleMessage    = "the deck changed since it was read; call get_deck again and redo the edit"
)

type agentDecks struct {
	cards *cards.Group
}

var _ deckops.Cards = agentDecks{}

func refuse(message string) error {
	return &deckops.RefusalError{Message: message}
}

func parseDeck(raw string, need bool) (uuid.UUID, error) {
	if !need && raw == "" {
		return uuid.UUID{}, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, refuse(fmt.Sprintf("invalid deck id %q", raw))
	}

	return id, nil
}

func agentError(err error) error {
	if err == nil {
		return nil
	}

	if problem, ok := errors.AsType[*format.Error](err); ok {
		return refuse(problem.Error())
	}

	if validation, ok := errors.AsType[*decksdomain.ValidationError](err); ok {
		return refuse(validation.Message)
	}

	if split, ok := errors.AsType[*transferusecase.SplitError](err); ok {
		return refuse(split.Message)
	}

	switch {
	case errors.Is(err, decksdomain.ErrFolderNotFound):
		return refuse(noFolderMessage)
	case errors.Is(err, transferusecase.ErrNotFound), errors.Is(err, decksdomain.ErrNotFound):
		return refuse(notFoundMessage)
	case errors.Is(err, transferusecase.ErrStale):
		return &deckops.RefusalError{Message: staleMessage, Stale: true}
	case errors.Is(err, transferusecase.ErrNoVersion):
		return refuse("version is required; read the deck first")
	case errors.Is(err, transferusecase.ErrBusy):
		return refuse(transferusecase.ErrBusy.Error())
	case errors.Is(err, transferusecase.ErrStorageFull):
		return refuse(transferusecase.ErrStorageFull.Error())
	}

	return fmt.Errorf("cards: %w", err)
}

func (a agentDecks) writable(ctx context.Context, userID, deckID uuid.UUID) error {
	deck, err := a.cards.Decks().Get(ctx, userID, deckID)
	if err != nil {
		return agentError(err)
	}

	if deck.AILocked {
		slog.InfoContext(ctx, "agent change refused on locked deck", "deck_id", deckID.String())
		return &deckops.RefusalError{Message: lockedMessage, Locked: true}
	}

	return nil
}

func folderPaths(folders []decksdomain.Folder) map[uuid.UUID]string {
	byID := make(map[uuid.UUID]decksdomain.Folder, len(folders))
	for _, f := range folders {
		byID[f.ID] = f
	}

	paths := make(map[uuid.UUID]string, len(folders))
	for _, f := range folders {
		var parts []string

		seen := map[uuid.UUID]bool{}
		for cur, ok := f, true; ok && !seen[cur.ID]; {
			seen[cur.ID] = true

			parts = append([]string{cur.Name}, parts...)
			if cur.ParentID == nil {
				break
			}

			cur, ok = byID[*cur.ParentID]
		}

		paths[f.ID] = strings.Join(parts, " / ")
	}

	return paths
}

func (a agentDecks) ListDecks(ctx context.Context, userID uuid.UUID) ([]deckops.Deck, error) {
	list, err := a.cards.Decks().List(ctx, userID)
	if err != nil {
		return nil, agentError(err)
	}

	folders, err := a.cards.Decks().Folders(ctx, userID)
	if err != nil {
		return nil, agentError(err)
	}

	ids := make([]uuid.UUID, 0, len(list))
	for _, d := range list {
		ids = append(ids, d.ID)
	}

	counts, err := a.cards.Cards().CountByDecks(ctx, ids)
	if err != nil {
		return nil, agentError(err)
	}

	paths := folderPaths(folders)
	out := make([]deckops.Deck, 0, len(list))

	for _, d := range list {
		item := deckops.Deck{
			ID:          d.ID.String(),
			Name:        d.Name,
			Description: d.Description,
			Cards:       counts[d.ID],
			Locked:      d.AILocked,
			Visibility:  string(d.Visibility),
			UpdatedAt:   d.UpdatedAt.UTC().Format(time.RFC3339),
		}
		if d.FolderID != nil {
			item.Folder = paths[*d.FolderID]
		}

		out = append(out, item)
	}

	return out, nil
}

func (a agentDecks) GetDocument(ctx context.Context, userID uuid.UUID, rawDeck string) (deckops.Document, error) {
	deckID, err := parseDeck(rawDeck, true)
	if err != nil {
		return deckops.Document{}, err
	}

	deck, err := a.cards.Decks().Get(ctx, userID, deckID)
	if err != nil {
		return deckops.Document{}, agentError(err)
	}

	doc, err := a.cards.Transfer().Document(ctx, userID, deckID)
	if err != nil {
		return deckops.Document{}, agentError(err)
	}

	return deckops.Document{
		DeckID: deckID.String(), JSON: string(doc.Body), Version: doc.Version, Locked: deck.AILocked,
	}, nil
}

func (a agentDecks) Import(
	ctx context.Context, userID uuid.UUID, json, rawDeck, name string,
) (deckops.Imported, error) {
	deckID, err := parseDeck(rawDeck, false)
	if err != nil {
		return deckops.Imported{}, err
	}

	opts := transferusecase.ImportOptions{Name: name}

	if deckID != uuid.Nil() {
		if err := a.writable(ctx, userID, deckID); err != nil {
			return deckops.Imported{}, err
		}

		opts.DeckID = &deckID
	}

	imported, err := a.cards.Transfer().Import(ctx, userID, []byte(json), opts)
	if err != nil {
		return deckops.Imported{}, agentError(err)
	}

	slog.InfoContext(ctx, "agent imported cards",
		"deck_id", imported.DeckID.String(), "cards", imported.Cards, "created", imported.Created)

	return deckops.Imported{DeckID: imported.DeckID.String(), Cards: imported.Cards, Created: imported.Created}, nil
}

func toPlan(p transferusecase.Plan) deckops.Plan {
	plan := deckops.Plan{
		Renamed:            p.Renamed,
		DescriptionChanged: p.DescriptionChanged,
		Created:            p.Created,
		Updated:            p.Updated,
		Deleted:            make([]deckops.DeletedCard, 0, len(p.Deleted)),
		ImagesRemoved:      p.ImagesRemoved,
		ImagesAdded:        p.ImagesAdded,
		Unchanged:          p.Unchanged,
	}
	for _, card := range p.Deleted {
		plan.Deleted = append(plan.Deleted, deckops.DeletedCard{ID: card.ID.String(), Question: card.Question})
	}

	return plan
}

func (a agentDecks) Apply(
	ctx context.Context, userID uuid.UUID, rawDeck, json, version string, dryRun bool,
) (deckops.Plan, deckops.Document, error) {
	deckID, err := parseDeck(rawDeck, true)
	if err != nil {
		return deckops.Plan{}, deckops.Document{}, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return deckops.Plan{}, deckops.Document{}, err
	}

	raw := []byte(json)
	if dryRun {
		plan, err := a.cards.Transfer().PlanDocument(ctx, userID, deckID, raw, version)
		if err != nil {
			return deckops.Plan{}, deckops.Document{}, agentError(err)
		}

		return toPlan(plan), deckops.Document{}, nil
	}

	plan, doc, err := a.cards.Transfer().ApplyDocument(ctx, userID, deckID, raw, version)
	if err != nil {
		return deckops.Plan{}, deckops.Document{}, agentError(err)
	}

	slog.InfoContext(ctx, "agent applied deck document",
		"deck_id", deckID.String(), "created", plan.Created, "updated", plan.Updated, "deleted", len(plan.Deleted))

	return toPlan(plan), deckops.Document{DeckID: deckID.String(), JSON: string(doc.Body), Version: doc.Version}, nil
}

func (a agentDecks) DeleteDeck(ctx context.Context, userID uuid.UUID, rawDeck string) (int, error) {
	deckID, err := parseDeck(rawDeck, true)
	if err != nil {
		return 0, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return 0, err
	}

	counts, err := a.cards.Cards().CountByDecks(ctx, []uuid.UUID{deckID})
	if err != nil {
		return 0, agentError(err)
	}

	if err := a.cards.Decks().Delete(ctx, userID, deckID); err != nil {
		return 0, agentError(err)
	}

	slog.InfoContext(ctx, "agent deleted deck", "deck_id", deckID.String(), "cards", counts[deckID])

	return counts[deckID], nil
}

func parseFolder(raw string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return nil, refuse(fmt.Sprintf("invalid folder id %q; call list_folders", raw))
	}

	return &id, nil
}

func (a agentDecks) folder(ctx context.Context, userID uuid.UUID, id *uuid.UUID) (deckops.Folder, error) {
	if id == nil {
		return deckops.Folder{}, nil
	}

	folders, err := a.cards.Decks().Folders(ctx, userID)
	if err != nil {
		return deckops.Folder{}, agentError(err)
	}

	return deckops.Folder{ID: id.String(), Path: folderPaths(folders)[*id]}, nil
}

func (a agentDecks) ListFolders(ctx context.Context, userID uuid.UUID) ([]deckops.Folder, error) {
	folders, err := a.cards.Decks().Folders(ctx, userID)
	if err != nil {
		return nil, agentError(err)
	}

	paths := folderPaths(folders)
	out := make([]deckops.Folder, 0, len(folders))

	for _, f := range folders {
		out = append(out, deckops.Folder{ID: f.ID.String(), Path: paths[f.ID]})
	}

	slices.SortFunc(out, func(x, y deckops.Folder) int { return strings.Compare(x.Path, y.Path) })

	return out, nil
}

func (a agentDecks) CreateFolder(
	ctx context.Context, userID uuid.UUID, name, rawParent string,
) (deckops.Folder, error) {
	parent, err := parseFolder(rawParent)
	if err != nil {
		return deckops.Folder{}, err
	}

	f, err := a.cards.Decks().CreateFolder(ctx, userID, name, parent)
	if err != nil {
		return deckops.Folder{}, agentError(err)
	}

	return a.folder(ctx, userID, &f.ID)
}

func (a agentDecks) SplitDeck(
	ctx context.Context, userID uuid.UUID, rawDeck string, size int,
) ([]deckops.SplitPart, error) {
	deckID, err := parseDeck(rawDeck, true)
	if err != nil {
		return nil, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return nil, err
	}

	decks, err := a.cards.Transfer().Split(ctx, userID, deckID, size)
	if err != nil {
		return nil, agentError(err)
	}

	ids := make([]uuid.UUID, 0, len(decks))
	for _, deck := range decks {
		ids = append(ids, deck.ID)
	}

	counts, err := a.cards.Cards().CountByDecks(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("count cards of the parts: %w", err)
	}

	out := make([]deckops.SplitPart, 0, len(decks))
	for _, deck := range decks {
		out = append(out, deckops.SplitPart{ID: deck.ID.String(), Name: deck.Name, Cards: counts[deck.ID]})
	}

	return out, nil
}

func (a agentDecks) MoveDeck(
	ctx context.Context, userID uuid.UUID, rawDeck, rawFolder string,
) (deckops.Folder, error) {
	deckID, err := parseDeck(rawDeck, true)
	if err != nil {
		return deckops.Folder{}, err
	}

	folderID, err := parseFolder(rawFolder)
	if err != nil {
		return deckops.Folder{}, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return deckops.Folder{}, err
	}

	if _, err := a.cards.Decks().Move(ctx, userID, deckID, folderID); err != nil {
		return deckops.Folder{}, agentError(err)
	}

	return a.folder(ctx, userID, folderID)
}
