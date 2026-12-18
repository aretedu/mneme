package assistant

import (
	"context"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/kit/audit"
)

const assistantActor = "assistant"

type actingAsAssistant struct {
	cards deckops.Cards
}

var _ deckops.Cards = actingAsAssistant{}

func as(ctx context.Context) context.Context {
	if audit.ActorFrom(ctx).Type == audit.ActorAgent {
		return ctx
	}

	return audit.WithActor(ctx, audit.Actor{Type: audit.ActorAgent, ID: assistantActor})
}

func (a actingAsAssistant) ListDecks(ctx context.Context, userID uuid.UUID) ([]deckops.Deck, error) {
	return a.cards.ListDecks(as(ctx), userID)
}

func (a actingAsAssistant) GetDocument(ctx context.Context, userID uuid.UUID, deckID string) (deckops.Document, error) {
	return a.cards.GetDocument(as(ctx), userID, deckID)
}

func (a actingAsAssistant) Import(
	ctx context.Context, userID uuid.UUID, json, deckID, name string,
) (deckops.Imported, error) {
	return a.cards.Import(as(ctx), userID, json, deckID, name)
}

func (a actingAsAssistant) Apply(
	ctx context.Context, userID uuid.UUID, deckID, json, version string, dryRun bool,
) (deckops.Plan, deckops.Document, error) {
	return a.cards.Apply(as(ctx), userID, deckID, json, version, dryRun)
}

func (a actingAsAssistant) ListFolders(ctx context.Context, userID uuid.UUID) ([]deckops.Folder, error) {
	return a.cards.ListFolders(as(ctx), userID)
}

func (a actingAsAssistant) CreateFolder(
	ctx context.Context, userID uuid.UUID, name, parentID string,
) (deckops.Folder, error) {
	return a.cards.CreateFolder(as(ctx), userID, name, parentID)
}

func (a actingAsAssistant) MoveDeck(
	ctx context.Context, userID uuid.UUID, deckID, folderID string,
) (deckops.Folder, error) {
	return a.cards.MoveDeck(as(ctx), userID, deckID, folderID)
}

func (a actingAsAssistant) SplitDeck(
	ctx context.Context, userID uuid.UUID, deckID string, size int,
) ([]deckops.SplitPart, error) {
	return a.cards.SplitDeck(as(ctx), userID, deckID, size)
}

func (a actingAsAssistant) DeleteDeck(ctx context.Context, userID uuid.UUID, deckID string) (int, error) {
	return a.cards.DeleteDeck(as(ctx), userID, deckID)
}
