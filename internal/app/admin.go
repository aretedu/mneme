package app

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aretedu/mneme-cards/internal/cards"
	cardsdomain "github.com/aretedu/mneme-cards/internal/cards/domain"
	cardsusecase "github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/plugins"
	"github.com/aretedu/mneme-cards/internal/review"
	reviewdomain "github.com/aretedu/mneme-cards/internal/review/domain"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
)

type adminServer struct {
	cardsv1.UnimplementedAdminServiceServer

	decks   *decks.Module
	cards   *cards.Module
	review  *review.Module
	plugins *plugins.Module
}

func (s adminServer) GetLibrarySummary(
	ctx context.Context, req *cardsv1.GetLibrarySummaryRequest,
) (*cardsv1.GetLibrarySummaryResponse, error) {
	userID, _, err := parseIDs(req.GetUserId(), "", false)
	if err != nil {
		return nil, err
	}

	folders, err := s.decks.Folders(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	deckList, err := s.decks.List(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	cardCount, err := s.cards.Count(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	summary, err := s.review.Summary(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	listed, err := s.plugins.Listing(ctx, userID, "")
	if err != nil {
		return nil, adminError(err)
	}

	resp := &cardsv1.GetLibrarySummaryResponse{
		Folders:      int64(len(folders)),
		Decks:        int64(len(deckList)),
		Cards:        int64(cardCount),
		ReviewsTotal: summary.Total,
	}

	for _, deck := range deckList {
		switch deck.Visibility {
		case decksdomain.Public:
			resp.PublicDecks++
		case decksdomain.Shared:
			resp.SharedDecks++
		case decksdomain.Private:
		}
	}

	if !summary.LastReviewAt.IsZero() {
		resp.LastReviewAt = timestamppb.New(summary.LastReviewAt)
	}

	for _, day := range summary.Daily {
		resp.DailyReviews = append(resp.DailyReviews, &cardsv1.DayCount{
			Day: day.Day.Format(time.DateOnly), Count: int64(day.Reviews),
		})
	}

	for _, plugin := range listed {
		if plugin.Installed {
			resp.InstalledPlugins = append(resp.InstalledPlugins, plugin.Manifest.ID)
		}
	}

	return resp, nil
}

func (s adminServer) ListFolders(
	ctx context.Context, req *cardsv1.ListFoldersRequest,
) (*cardsv1.ListFoldersResponse, error) {
	userID, _, err := parseIDs(req.GetUserId(), "", false)
	if err != nil {
		return nil, err
	}

	folders, err := s.decks.Folders(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*cardsv1.Folder, 0, len(folders))
	for _, folder := range folders {
		out = append(out, &cardsv1.Folder{
			Id:        folder.ID.String(),
			ParentId:  optionalID(folder.ParentID),
			Name:      folder.Name,
			CreatedAt: timestamppb.New(folder.CreatedAt),
			UpdatedAt: timestamppb.New(folder.UpdatedAt),
		})
	}

	return &cardsv1.ListFoldersResponse{Folders: out}, nil
}

func (s adminServer) ListUserDecks(
	ctx context.Context, req *cardsv1.ListUserDecksRequest,
) (*cardsv1.ListUserDecksResponse, error) {
	userID, _, err := parseIDs(req.GetUserId(), "", false)
	if err != nil {
		return nil, err
	}

	deckList, err := s.decks.List(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	ids := make([]uuid.UUID, 0, len(deckList))
	for _, deck := range deckList {
		ids = append(ids, deck.ID)
	}

	counts, err := s.cards.CountByDecks(ctx, ids)
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*cardsv1.Deck, 0, len(deckList))

	for _, deck := range deckList {
		algorithm, err := s.review.Algorithm(ctx, userID, deck.ID)
		if err != nil {
			return nil, adminError(err)
		}

		out = append(out, deckToProto(deck, counts[deck.ID], algorithm))
	}

	return &cardsv1.ListUserDecksResponse{Decks: out}, nil
}

func (s adminServer) GetDeckCards(
	ctx context.Context, req *cardsv1.GetDeckCardsRequest,
) (*cardsv1.GetDeckCardsResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	deck, err := s.decks.Get(ctx, userID, deckID)
	if err != nil {
		return nil, adminError(err)
	}

	list, err := s.cards.List(ctx, userID, cardsusecase.ListFilter{DeckID: &deckID})
	if err != nil {
		return nil, adminError(err)
	}

	states, err := s.review.States(ctx, userID, deckID)
	if err != nil {
		return nil, adminError(err)
	}

	algorithm, err := s.review.Algorithm(ctx, userID, deckID)
	if err != nil {
		return nil, adminError(err)
	}

	byCard := make(map[uuid.UUID]reviewdomain.State, len(states))
	for _, state := range states {
		byCard[state.CardID] = state
	}

	out := make([]*cardsv1.Card, 0, len(list))

	for _, card := range list {
		converted, err := cardToProto(card)
		if err != nil {
			return nil, err
		}

		if state, ok := byCard[card.ID]; ok && !state.IsNew() {
			converted.Review = stateToProto(state)
		}

		out = append(out, converted)
	}

	return &cardsv1.GetDeckCardsResponse{Deck: deckToProto(deck, len(list), algorithm), Cards: out}, nil
}

func (s adminServer) ListReviewLog(
	ctx context.Context, req *cardsv1.ListReviewLogRequest,
) (*cardsv1.ListReviewLogResponse, error) {
	userID, _, err := parseIDs(req.GetUserId(), "", false)
	if err != nil {
		return nil, err
	}

	var before time.Time
	if req.GetBefore() != nil {
		before = req.GetBefore().AsTime()
	}

	entries, err := s.review.Log(ctx, userID, before, int(req.GetLimit()))
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*cardsv1.ReviewEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, &cardsv1.ReviewEntry{
			Id:           entry.ID.String(),
			CardId:       entry.CardID.String(),
			Grade:        int32(entry.Grade),
			WasNew:       entry.WasNew,
			IntervalDays: int32(entry.IntervalDays),
			Algorithm:    string(entry.Algorithm),
			ReviewedAt:   timestamppb.New(entry.ReviewedAt),
		})
	}

	return &cardsv1.ListReviewLogResponse{Entries: out}, nil
}

func (s adminServer) UnpublishDeck(
	ctx context.Context, req *cardsv1.UnpublishDeckRequest,
) (*cardsv1.UnpublishDeckResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	if _, err := s.decks.Unpublish(ctx, userID, deckID); err != nil {
		return nil, adminError(err)
	}

	return &cardsv1.UnpublishDeckResponse{}, nil
}

func (s adminServer) RemoveDeck(
	ctx context.Context, req *cardsv1.RemoveDeckRequest,
) (*cardsv1.RemoveDeckResponse, error) {
	userID, deckID, err := parseIDs(req.GetUserId(), req.GetDeckId(), true)
	if err != nil {
		return nil, err
	}

	if err := s.decks.Delete(ctx, userID, deckID); err != nil {
		return nil, adminError(err)
	}

	return &cardsv1.RemoveDeckResponse{}, nil
}

func adminError(err error) error {
	switch {
	case errors.Is(err, decksdomain.ErrNotFound), errors.Is(err, cardsdomain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, decksdomain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return err
}

func deckToProto(deck decksdomain.Deck, cardCount int, algorithm string) *cardsv1.Deck {
	out := &cardsv1.Deck{
		Id:          deck.ID.String(),
		FolderId:    optionalID(deck.FolderID),
		Name:        deck.Name,
		Description: deck.Description,
		Visibility:  string(deck.Visibility),
		AiLocked:    deck.AILocked,
		Cards:       int64(cardCount),
		Copies:      int64(deck.Copies),
		CreatedAt:   timestamppb.New(deck.CreatedAt),
		UpdatedAt:   timestamppb.New(deck.UpdatedAt),
		Algorithm:   algorithm,
	}

	if deck.Origin != nil {
		out.OriginDeckId = deck.Origin.DeckID.String()
		out.OriginAuthorId = deck.Origin.AuthorID.String()
	}

	if deck.PublishedAt != nil {
		out.PublishedAt = timestamppb.New(*deck.PublishedAt)
	}

	return out
}

func cardToProto(card cardsdomain.Card) (*cardsv1.Card, error) {
	front, err := json.Marshal(card.Front)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode card %s: %v", card.ID, err)
	}

	back, err := json.Marshal(card.Back)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode card %s: %v", card.ID, err)
	}

	out := &cardsv1.Card{
		Id:        card.ID.String(),
		FrontJson: string(front),
		BackJson:  string(back),
		CreatedAt: timestamppb.New(card.CreatedAt),
		UpdatedAt: timestamppb.New(card.UpdatedAt),
	}

	if card.Image != nil {
		out.ImageFileId = card.Image.FileID.String()
	}

	return out, nil
}

func stateToProto(state reviewdomain.State) *cardsv1.ReviewState {
	out := &cardsv1.ReviewState{
		DueAt:        timestamppb.New(state.DueAt),
		ReviewedAt:   timestamppb.New(state.ReviewedAt),
		Reviews:      int32(state.Reviews),
		Lapses:       int32(state.Lapses),
		Streak:       int32(state.Streak),
		IntervalDays: int32(state.IntervalDays),
	}

	if !state.RetiredAt.IsZero() {
		out.RetiredAt = timestamppb.New(state.RetiredAt)
	}

	return out
}

func optionalID(id *uuid.UUID) string {
	if id == nil {
		return ""
	}

	return id.String()
}
