package cards

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-assistant/internal/tools"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
)

type Client struct {
	client  cardsv1.AgentServiceClient
	timeout time.Duration
}

var _ tools.Cards = (*Client)(nil)

func New(client cardsv1.AgentServiceClient, timeout time.Duration) *Client {
	return &Client{client: client, timeout: timeout}
}

func refusal(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.NotFound:
		return &tools.Refusal{Message: "deck not found; call list_decks to see the user's decks"}
	case codes.FailedPrecondition, codes.InvalidArgument, codes.ResourceExhausted:
		return &tools.Refusal{Message: st.Message()}
	case codes.Aborted:
		return &tools.Refusal{Message: "the deck changed since it was read; call get_deck again and redo the edit", Stale: true}
	}
	return fmt.Errorf("cards: %w", err)
}

func (c *Client) ListDecks(ctx context.Context, userID uuid.UUID) ([]tools.Deck, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.ListDecks(ctx, &cardsv1.ListDecksRequest{UserId: userID.String()})
	if err != nil {
		return nil, refusal(err)
	}
	out := make([]tools.Deck, 0, len(resp.GetDecks()))
	for _, d := range resp.GetDecks() {
		out = append(out, tools.Deck{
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

func document(d *cardsv1.DeckDocument) tools.Document {
	return tools.Document{DeckID: d.GetDeckId(), JSON: d.GetJson(), Version: d.GetVersion(), Locked: d.GetAiLocked()}
}

func (c *Client) GetDocument(ctx context.Context, userID uuid.UUID, deckID string) (tools.Document, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.GetDeckDocument(ctx, &cardsv1.GetDeckDocumentRequest{UserId: userID.String(), DeckId: deckID})
	if err != nil {
		return tools.Document{}, refusal(err)
	}
	return document(resp.GetDocument()), nil
}

func (c *Client) Import(ctx context.Context, userID uuid.UUID, json, deckID, name string) (tools.Imported, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.ImportDeck(ctx, &cardsv1.ImportDeckRequest{UserId: userID.String(), Json: json, DeckId: deckID, Name: name})
	if err != nil {
		return tools.Imported{}, refusal(err)
	}
	return tools.Imported{DeckID: resp.GetDeckId(), Cards: int(resp.GetCards()), Created: resp.GetCreated()}, nil
}

func (c *Client) Apply(ctx context.Context, userID uuid.UUID, deckID, json, version string, dryRun bool) (tools.Plan, tools.Document, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.ApplyDeckDocument(ctx, &cardsv1.ApplyDeckDocumentRequest{UserId: userID.String(), DeckId: deckID, Json: json, Version: version, DryRun: dryRun})
	if err != nil {
		return tools.Plan{}, tools.Document{}, refusal(err)
	}
	p := resp.GetPlan()
	plan := tools.Plan{
		Renamed:            p.GetRenamed(),
		DescriptionChanged: p.GetDescriptionChanged(),
		Created:            int(p.GetCreated()),
		Updated:            int(p.GetUpdated()),
		Deleted:            []tools.DeletedCard{},
		ImagesRemoved:      int(p.GetImagesRemoved()),
		ImagesAdded:        int(p.GetImagesAdded()),
		Unchanged:          int(p.GetUnchanged()),
	}
	for _, d := range p.GetDeleted() {
		plan.Deleted = append(plan.Deleted, tools.DeletedCard{ID: d.GetId(), Question: d.GetQuestion()})
	}
	return plan, document(resp.GetDocument()), nil
}

func (c *Client) DeleteDeck(ctx context.Context, userID uuid.UUID, deckID string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.DeleteDeck(ctx, &cardsv1.DeleteDeckRequest{UserId: userID.String(), DeckId: deckID})
	if err != nil {
		return 0, refusal(err)
	}
	return int(resp.GetCards()), nil
}
