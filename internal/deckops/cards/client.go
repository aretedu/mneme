package cards

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-assistant/internal/deckops"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	"github.com/aretedu/mneme-kit/audit"
)

type Client struct {
	client  cardsv1.AgentServiceClient
	timeout time.Duration
}

var _ deckops.Cards = (*Client)(nil)

func New(client cardsv1.AgentServiceClient, timeout time.Duration) *Client {
	return &Client{client: client, timeout: timeout}
}

const assistantActor = "assistant"

func (c *Client) call(ctx context.Context) (context.Context, context.CancelFunc) {
	actor := audit.ActorFrom(ctx)
	if actor.Type != audit.ActorAgent {
		actor = audit.Actor{Type: audit.ActorAgent, ID: assistantActor}
	}

	return context.WithTimeout(audit.OutgoingActor(ctx, actor), c.timeout)
}

func refusal(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Code() {
	case codes.NotFound:
		return &deckops.RefusalError{Message: "deck not found; call list_decks to see the user's decks"}
	case codes.FailedPrecondition:
		return &deckops.RefusalError{Message: st.Message(), Locked: true}
	case codes.InvalidArgument, codes.ResourceExhausted:
		return &deckops.RefusalError{Message: st.Message()}
	case codes.Aborted:
		return &deckops.RefusalError{Message: "the deck changed since it was read; call get_deck again and redo the " +
			"edit", Stale: true}
	default:
		return fmt.Errorf("cards: %w", err)
	}
}

func (c *Client) ListDecks(ctx context.Context, userID uuid.UUID) ([]deckops.Deck, error) {
	ctx, cancel := c.call(ctx)
	defer cancel()

	resp, err := c.client.ListDecks(ctx, &cardsv1.ListDecksRequest{UserId: userID.String()})
	if err != nil {
		return nil, refusal(err)
	}

	out := make([]deckops.Deck, 0, len(resp.GetDecks()))
	for _, d := range resp.GetDecks() {
		out = append(out, deckops.Deck{
			ID:          d.GetId(),
			Name:        d.GetName(),
			Description: d.GetDescription(),
			Cards:       int(d.GetCards()),
			Folder:      d.GetFolderPath(),
			Locked:      d.GetAiLocked(),
			Visibility:  d.GetVisibility(),
			UpdatedAt:   d.GetUpdatedAt(),
		})
	}

	return out, nil
}

func document(d *cardsv1.DeckDocument) deckops.Document {
	return deckops.Document{DeckID: d.GetDeckId(), JSON: d.GetJson(), Version: d.GetVersion(), Locked: d.GetAiLocked()}
}

func (c *Client) GetDocument(ctx context.Context, userID uuid.UUID, deckID string) (deckops.Document, error) {
	ctx, cancel := c.call(ctx)
	defer cancel()

	resp, err := c.client.GetDeckDocument(ctx, &cardsv1.GetDeckDocumentRequest{UserId: userID.String(), DeckId: deckID})
	if err != nil {
		return deckops.Document{}, refusal(err)
	}

	return document(resp.GetDocument()), nil
}

func (c *Client) Import(ctx context.Context, userID uuid.UUID, json, deckID, name string) (deckops.Imported, error) {
	ctx, cancel := c.call(ctx)
	defer cancel()

	resp, err := c.client.ImportDeck(ctx, &cardsv1.ImportDeckRequest{
		UserId: userID.String(), Json: json,
		DeckId: deckID, Name: name,
	})
	if err != nil {
		return deckops.Imported{}, refusal(err)
	}

	return deckops.Imported{DeckID: resp.GetDeckId(), Cards: int(resp.GetCards()), Created: resp.GetCreated()}, nil
}

func (c *Client) Apply(
	ctx context.Context, userID uuid.UUID, deckID, json, version string, dryRun bool,
) (deckops.Plan, deckops.Document, error) {
	ctx, cancel := c.call(ctx)
	defer cancel()

	resp, err := c.client.ApplyDeckDocument(ctx, &cardsv1.ApplyDeckDocumentRequest{
		UserId: userID.String(),
		DeckId: deckID, Json: json, Version: version, DryRun: dryRun,
	})
	if err != nil {
		return deckops.Plan{}, deckops.Document{}, refusal(err)
	}

	p := resp.GetPlan()

	plan := deckops.Plan{
		Renamed:            p.GetRenamed(),
		DescriptionChanged: p.GetDescriptionChanged(),
		Created:            int(p.GetCreated()),
		Updated:            int(p.GetUpdated()),
		Deleted:            []deckops.DeletedCard{},
		ImagesRemoved:      int(p.GetImagesRemoved()),
		ImagesAdded:        int(p.GetImagesAdded()),
		Unchanged:          int(p.GetUnchanged()),
	}
	for _, d := range p.GetDeleted() {
		plan.Deleted = append(plan.Deleted, deckops.DeletedCard{ID: d.GetId(), Question: d.GetQuestion()})
	}

	return plan, document(resp.GetDocument()), nil
}

func (c *Client) DeleteDeck(ctx context.Context, userID uuid.UUID, deckID string) (int, error) {
	ctx, cancel := c.call(ctx)
	defer cancel()

	resp, err := c.client.DeleteDeck(ctx, &cardsv1.DeleteDeckRequest{UserId: userID.String(), DeckId: deckID})
	if err != nil {
		return 0, refusal(err)
	}

	return int(resp.GetCards()), nil
}
