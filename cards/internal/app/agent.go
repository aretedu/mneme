package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/transfer"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	transferusecase "github.com/aretedu/mneme-cards/internal/transfer/usecase"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
)

const lockedMessage = "the owner locked this deck against changes by AI; it can only be read"

type deckCounter interface {
	CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error)
}

type agentServer struct {
	cardsv1.UnimplementedAgentServiceServer

	decks    *decks.Module
	cards    deckCounter
	transfer *transfer.Module
}

func parseIDs(userRaw, deckRaw string, needDeck bool) (uuid.UUID, uuid.UUID, error) {
	userID, err := uuid.Parse(userRaw)
	if err != nil || userID == uuid.Nil() {
		return uuid.UUID{}, uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", userRaw)
	}

	if !needDeck && deckRaw == "" {
		return userID, uuid.UUID{}, nil
	}

	deckID, err := uuid.Parse(deckRaw)
	if err != nil || deckID == uuid.Nil() {
		return uuid.UUID{}, uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid deck id %q", deckRaw)
	}

	return userID, deckID, nil
}

func agentError(err error) error {
	if err == nil {
		return nil
	}

	if problem, ok := errors.AsType[*format.Error](err); ok {
		return status.Error(codes.InvalidArgument, problem.Error())
	}

	if validation, ok := errors.AsType[*decksdomain.ValidationError](err); ok {
		return status.Error(codes.InvalidArgument, validation.Message)
	}

	switch {
	case errors.Is(err, transferusecase.ErrNotFound), errors.Is(err, decksdomain.ErrNotFound):
		return status.Error(codes.NotFound, "deck not found")
	case errors.Is(err, transferusecase.ErrStale):
		return status.Error(codes.Aborted, transferusecase.ErrStale.Error())
	case errors.Is(err, transferusecase.ErrNoVersion):
		return status.Error(codes.InvalidArgument, "version is required; read the deck first")
	case errors.Is(err, transferusecase.ErrBusy):
		return status.Error(codes.ResourceExhausted, transferusecase.ErrBusy.Error())
	case errors.Is(err, transferusecase.ErrStorageFull):
		return status.Error(codes.ResourceExhausted, transferusecase.ErrStorageFull.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "cancelled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "timed out")
	}

	return err
}

func (a agentServer) writable(ctx context.Context, userID, deckID uuid.UUID) error {
	deck, err := a.decks.Get(ctx, userID, deckID)
	if err != nil {
		return agentError(err)
	}

	if deck.AILocked {
		slog.InfoContext(ctx, "agent change refused on locked deck", "deck_id", deckID.String())
		return status.Error(codes.FailedPrecondition, lockedMessage)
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

func (a agentServer) ListDecks(ctx context.Context, req *cardsv1.ListDecksRequest) (*cardsv1.ListDecksResponse, error) {
	userID, _, err := parseIDs(req.GetUserId(), "", false)
	if err != nil {
		return nil, err
	}

	list, err := a.decks.List(ctx, userID)
	if err != nil {
		return nil, agentError(err)
	}

	folders, err := a.decks.Folders(ctx, userID)
	if err != nil {
		return nil, agentError(err)
	}

	ids := make([]uuid.UUID, 0, len(list))
	for _, d := range list {
		ids = append(ids, d.ID)
	}

	counts, err := a.cards.CountByDecks(ctx, ids)
	if err != nil {
		return nil, agentError(err)
	}

	paths := folderPaths(folders)
	resp := &cardsv1.ListDecksResponse{}

	for _, d := range list {
		item := &cardsv1.AgentDeck{
			Id:          d.ID.String(),
			Name:        d.Name,
			Description: d.Description,
			Cards:       int32(counts[d.ID]),
			AiLocked:    d.AILocked,
			Visibility:  string(d.Visibility),
			UpdatedAt:   d.UpdatedAt.UTC().Format(time.RFC3339),
		}
		if d.FolderID != nil {
			item.FolderPath = paths[*d.FolderID]
		}

		resp.Decks = append(resp.Decks, item)
	}

	return resp, nil
}

func (a agentServer) document(ctx context.Context, userID, deckID uuid.UUID) (*cardsv1.DeckDocument, error) {
	deck, err := a.decks.Get(ctx, userID, deckID)
	if err != nil {
		return nil, agentError(err)
	}

	doc, err := a.transfer.Document(ctx, userID, deckID)
	if err != nil {
		return nil, agentError(err)
	}

	return &cardsv1.DeckDocument{
		DeckId: deckID.String(), Json: string(doc.Body), Version: doc.Version, AiLocked: deck.AILocked,
	}, nil
}

func (a agentServer) GetDeckDocument(
	ctx context.Context, req *cardsv1.GetDeckDocumentRequest,
) (*cardsv1.GetDeckDocumentResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	doc, err := a.document(ctx, userID, deckID)
	if err != nil {
		return nil, err
	}

	return &cardsv1.GetDeckDocumentResponse{Document: doc}, nil
}

func (a agentServer) ImportDeck(
	ctx context.Context, req *cardsv1.ImportDeckRequest,
) (*cardsv1.ImportDeckResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), false)
	if err != nil {
		return nil, err
	}

	opts := transferusecase.ImportOptions{Name: req.GetName()}

	if deckID != uuid.Nil() {
		if err := a.writable(ctx, userID, deckID); err != nil {
			return nil, err
		}

		opts.DeckID = &deckID
	}

	imported, err := a.transfer.Import(ctx, userID, []byte(req.GetJson()), opts)
	if err != nil {
		return nil, agentError(err)
	}

	slog.InfoContext(ctx, "agent imported cards",
		"deck_id", imported.DeckID.String(), "cards", imported.Cards, "created", imported.Created)

	return &cardsv1.ImportDeckResponse{
		DeckId: imported.DeckID.String(), Cards: int32(imported.Cards), Created: imported.Created,
	}, nil
}

func toPlan(p transferusecase.Plan) *cardsv1.DocumentPlan {
	plan := &cardsv1.DocumentPlan{
		Renamed:            p.Renamed,
		DescriptionChanged: p.DescriptionChanged,
		Created:            int32(p.Created),
		Updated:            int32(p.Updated),
		ImagesRemoved:      int32(p.ImagesRemoved),
		ImagesAdded:        int32(p.ImagesAdded),
		Unchanged:          int32(p.Unchanged),
	}
	for _, card := range p.Deleted {
		plan.Deleted = append(plan.Deleted, &cardsv1.DeletedCard{Id: card.ID.String(), Question: card.Question})
	}

	return plan
}

func (a agentServer) ApplyDeckDocument(
	ctx context.Context, req *cardsv1.ApplyDeckDocumentRequest,
) (*cardsv1.ApplyDeckDocumentResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return nil, err
	}

	raw := []byte(req.GetJson())
	if req.GetDryRun() {
		plan, err := a.transfer.PlanDocument(ctx, userID, deckID, raw, req.GetVersion())
		if err != nil {
			return nil, agentError(err)
		}

		return &cardsv1.ApplyDeckDocumentResponse{Plan: toPlan(plan)}, nil
	}

	plan, doc, err := a.transfer.ApplyDocument(ctx, userID, deckID, raw, req.GetVersion())
	if err != nil {
		return nil, agentError(err)
	}

	slog.InfoContext(ctx, "agent applied deck document",
		"deck_id", deckID.String(), "created", plan.Created, "updated", plan.Updated, "deleted", len(plan.Deleted))

	return &cardsv1.ApplyDeckDocumentResponse{
		Plan:     toPlan(plan),
		Document: &cardsv1.DeckDocument{DeckId: deckID.String(), Json: string(doc.Body), Version: doc.Version},
	}, nil
}

func (a agentServer) DeleteDeck(
	ctx context.Context, req *cardsv1.DeleteDeckRequest,
) (*cardsv1.DeleteDeckResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	if err := a.writable(ctx, userID, deckID); err != nil {
		return nil, err
	}

	counts, err := a.cards.CountByDecks(ctx, []uuid.UUID{deckID})
	if err != nil {
		return nil, agentError(err)
	}

	if err := a.decks.Delete(ctx, userID, deckID); err != nil {
		return nil, agentError(err)
	}

	slog.InfoContext(ctx, "agent deleted deck", "deck_id", deckID.String(), "cards", counts[deckID])

	return &cardsv1.DeleteDeckResponse{Cards: int32(counts[deckID])}, nil
}
