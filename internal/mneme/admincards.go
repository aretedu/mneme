package mneme

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/cards"
	cardsdomain "github.com/aretedu/mneme/internal/cards/cards/domain"
	cardsusecase "github.com/aretedu/mneme/internal/cards/cards/usecase"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	reviewdomain "github.com/aretedu/mneme/internal/cards/review/domain"
)

type adminCards struct {
	cards *cards.Group
}

var _ console.Cards = adminCards{}

func cardsError(err error) error {
	switch {
	case errors.Is(err, decksdomain.ErrNotFound), errors.Is(err, cardsdomain.ErrNotFound):
		return fmt.Errorf("%w: %w", console.ErrNotFound, err)
	case errors.Is(err, decksdomain.ErrInvalid):
		return fmt.Errorf("%w: %w", console.ErrInvalid, err)
	}

	return err
}

func (a adminCards) LibrarySummary(ctx context.Context, userID uuid.UUID) (console.LibrarySummary, error) {
	folders, err := a.cards.Decks().Folders(ctx, userID)
	if err != nil {
		return console.LibrarySummary{}, cardsError(err)
	}

	deckList, err := a.cards.Decks().List(ctx, userID)
	if err != nil {
		return console.LibrarySummary{}, cardsError(err)
	}

	cardCount, err := a.cards.Cards().Count(ctx, userID)
	if err != nil {
		return console.LibrarySummary{}, cardsError(err)
	}

	summary, err := a.cards.Review().Summary(ctx, userID)
	if err != nil {
		return console.LibrarySummary{}, cardsError(err)
	}

	listed, err := a.cards.Plugins().Listing(ctx, userID, "")
	if err != nil {
		return console.LibrarySummary{}, cardsError(err)
	}

	out := console.LibrarySummary{
		Folders:          int64(len(folders)),
		Decks:            int64(len(deckList)),
		Cards:            int64(cardCount),
		ReviewsTotal:     summary.Total,
		LastReviewAt:     console.Time(summary.LastReviewAt),
		DailyReviews:     make([]console.DayCount, 0, len(summary.Daily)),
		InstalledPlugins: []string{},
	}

	for _, deck := range deckList {
		switch deck.Visibility {
		case decksdomain.Public:
			out.PublicDecks++
		case decksdomain.Shared:
			out.SharedDecks++
		case decksdomain.Private:
		}
	}

	for _, day := range summary.Daily {
		out.DailyReviews = append(out.DailyReviews, console.DayCount{
			Day: day.Day.Format(time.DateOnly), Count: int64(day.Reviews),
		})
	}

	for _, plugin := range listed {
		if plugin.Installed {
			out.InstalledPlugins = append(out.InstalledPlugins, plugin.Manifest.ID)
		}
	}

	return out, nil
}

func (a adminCards) Folders(ctx context.Context, userID uuid.UUID) (console.Folders, error) {
	folders, err := a.cards.Decks().Folders(ctx, userID)
	if err != nil {
		return console.Folders{}, cardsError(err)
	}

	out := make([]console.Folder, 0, len(folders))
	for _, folder := range folders {
		out = append(out, console.Folder{
			ID:        folder.ID.String(),
			ParentID:  optionalID(folder.ParentID),
			Name:      folder.Name,
			CreatedAt: console.Time(folder.CreatedAt),
			UpdatedAt: console.Time(folder.UpdatedAt),
		})
	}

	return console.Folders{Folders: out}, nil
}

func (a adminCards) Decks(ctx context.Context, userID uuid.UUID) (console.Decks, error) {
	deckList, err := a.cards.Decks().List(ctx, userID)
	if err != nil {
		return console.Decks{}, cardsError(err)
	}

	ids := make([]uuid.UUID, 0, len(deckList))
	for _, deck := range deckList {
		ids = append(ids, deck.ID)
	}

	counts, err := a.cards.Cards().CountByDecks(ctx, ids)
	if err != nil {
		return console.Decks{}, cardsError(err)
	}

	out := make([]console.Deck, 0, len(deckList))

	for _, deck := range deckList {
		algorithm, err := a.cards.Review().Algorithm(ctx, userID, deck.ID)
		if err != nil {
			return console.Decks{}, cardsError(err)
		}

		out = append(out, toDeck(deck, counts[deck.ID], algorithm))
	}

	return console.Decks{Decks: out}, nil
}

func (a adminCards) DeckCards(ctx context.Context, userID, deckID uuid.UUID) (console.DeckCards, error) {
	deck, err := a.cards.Decks().Get(ctx, userID, deckID)
	if err != nil {
		return console.DeckCards{}, cardsError(err)
	}

	list, err := a.cards.Cards().List(ctx, userID, cardsusecase.ListFilter{DeckID: &deckID})
	if err != nil {
		return console.DeckCards{}, cardsError(err)
	}

	states, err := a.cards.Review().States(ctx, userID, deckID)
	if err != nil {
		return console.DeckCards{}, cardsError(err)
	}

	algorithm, err := a.cards.Review().Algorithm(ctx, userID, deckID)
	if err != nil {
		return console.DeckCards{}, cardsError(err)
	}

	byCard := make(map[uuid.UUID]reviewdomain.State, len(states))
	for _, state := range states {
		byCard[state.CardID] = state
	}

	out := make([]console.Card, 0, len(list))

	for _, card := range list {
		converted, err := toCard(card)
		if err != nil {
			return console.DeckCards{}, err
		}

		if state, ok := byCard[card.ID]; ok && !state.IsNew() {
			converted.Review = toReviewState(state)
		}

		out = append(out, converted)
	}

	converted := toDeck(deck, len(list), algorithm)

	return console.DeckCards{Deck: &converted, Cards: out}, nil
}

func (a adminCards) ReviewLog(
	ctx context.Context, userID uuid.UUID, before time.Time, limit int,
) (console.ReviewLog, error) {
	entries, err := a.cards.Review().Log(ctx, userID, before, limit)
	if err != nil {
		return console.ReviewLog{}, cardsError(err)
	}

	out := make([]console.ReviewEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, console.ReviewEntry{
			ID:           entry.ID.String(),
			CardID:       entry.CardID.String(),
			Grade:        int(entry.Grade),
			WasNew:       entry.WasNew,
			IntervalDays: entry.IntervalDays,
			Algorithm:    string(entry.Algorithm),
			ReviewedAt:   console.Time(entry.ReviewedAt),
		})
	}

	return console.ReviewLog{Entries: out}, nil
}

func (a adminCards) UnpublishDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	if _, err := a.cards.Decks().Unpublish(ctx, userID, deckID); err != nil {
		return cardsError(err)
	}

	return nil
}

func (a adminCards) RemoveDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	return cardsError(a.cards.Decks().Delete(ctx, userID, deckID))
}

func toDeck(deck decksdomain.Deck, cardCount int, algorithm string) console.Deck {
	out := console.Deck{
		ID:          deck.ID.String(),
		FolderID:    optionalID(deck.FolderID),
		Name:        deck.Name,
		Description: deck.Description,
		Visibility:  string(deck.Visibility),
		AILocked:    deck.AILocked,
		Cards:       int64(cardCount),
		Copies:      int64(deck.Copies),
		PublishedAt: console.OptionalTime(deck.PublishedAt),
		CreatedAt:   console.Time(deck.CreatedAt),
		UpdatedAt:   console.Time(deck.UpdatedAt),
		Algorithm:   algorithm,
	}

	if deck.Origin != nil {
		out.OriginDeckID = deck.Origin.DeckID.String()
		out.OriginAuthorID = deck.Origin.AuthorID.String()
	}

	return out
}

func toCard(card cardsdomain.Card) (console.Card, error) {
	front, err := json.Marshal(card.Front)
	if err != nil {
		return console.Card{}, fmt.Errorf("encode card %s: %w", card.ID, err)
	}

	back, err := json.Marshal(card.Back)
	if err != nil {
		return console.Card{}, fmt.Errorf("encode card %s: %w", card.ID, err)
	}

	out := console.Card{
		ID:        card.ID.String(),
		FrontJSON: string(front),
		BackJSON:  string(back),
		CreatedAt: console.Time(card.CreatedAt),
		UpdatedAt: console.Time(card.UpdatedAt),
	}

	if card.Image != nil {
		out.ImageFileID = card.Image.FileID.String()
	}

	return out, nil
}

func toReviewState(state reviewdomain.State) *console.ReviewState {
	return &console.ReviewState{
		DueAt:        console.Time(state.DueAt),
		ReviewedAt:   console.Time(state.ReviewedAt),
		Reviews:      state.Reviews,
		Lapses:       state.Lapses,
		Streak:       state.Streak,
		IntervalDays: state.IntervalDays,
		RetiredAt:    console.Time(state.RetiredAt),
	}
}

func optionalID(id *uuid.UUID) string {
	if id == nil {
		return ""
	}

	return id.String()
}
