package usecase

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf8"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/registry"

var tracer = telemetry.Tracer(instrumentation)

type Service struct {
	decks   Decks
	cards   Cards
	authors Authors
}

var _ Registry = (*Service)(nil)

func NewService(decks Decks, cards Cards, authors Authors) *Service {
	return &Service{decks: decks, cards: cards, authors: authors}
}

func (s *Service) Browse(ctx context.Context, query string, limit, offset int) (_ []Summary, err error) {
	ctx, span := tracer.Start(ctx, "registry.Browse")
	defer func() { telemetry.End(span, err) }()

	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) > MaxQueryLength {
		return nil, &ValidationError{Message: fmt.Sprintf("query must be at most %d characters", MaxQueryLength)}
	}

	if limit < 1 || limit > MaxPageSize || offset < 0 || offset > MaxOffset {
		return nil, &ValidationError{
			Message: fmt.Sprintf("limit must be 1..%d and offset 0..%d", MaxPageSize, MaxOffset),
		}
	}

	decks, err := s.decks.ListPublic(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list public decks: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(decks))
	for _, deck := range decks {
		ids = append(ids, deck.ID)
	}

	counts, err := s.cards.Count(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("count cards: %w", err)
	}

	authors := s.lookup(ctx, decks...)

	out := make([]Summary, 0, len(decks))
	for _, deck := range decks {
		out = append(out, summarize(deck, AccessPublic, counts[deck.ID], authors))
	}

	span.SetAttributes(attribute.Int("mneme.results", len(out)))

	return out, nil
}

func (s *Service) Public(ctx context.Context, id uuid.UUID) (Detail, error) {
	deck, err := s.decks.Public(ctx, id)
	if err != nil {
		return Detail{}, err
	}

	return s.detail(ctx, deck, AccessPublic)
}

func (s *Service) Shared(ctx context.Context, token string) (Detail, error) {
	deck, err := s.decks.Shared(ctx, token)
	if err != nil {
		return Detail{}, err
	}

	return s.detail(ctx, deck, AccessShared)
}

func (s *Service) CopyPublic(ctx context.Context, userID, id uuid.UUID) (Copied, error) {
	deck, err := s.decks.Public(ctx, id)
	if err != nil {
		return Copied{}, err
	}

	return s.copy(ctx, userID, deck)
}

func (s *Service) CopyShared(ctx context.Context, userID uuid.UUID, token string) (Copied, error) {
	deck, err := s.decks.Shared(ctx, token)
	if err != nil {
		return Copied{}, err
	}

	return s.copy(ctx, userID, deck)
}

func (s *Service) PublicImage(ctx context.Context, deckID, cardID uuid.UUID) (io.ReadCloser, ImageInfo, error) {
	deck, err := s.decks.Public(ctx, deckID)
	if err != nil {
		return nil, ImageInfo{}, err
	}

	return s.cards.OpenImage(ctx, deck.ID, cardID)
}

func (s *Service) SharedImage(ctx context.Context, token string, cardID uuid.UUID) (io.ReadCloser, ImageInfo, error) {
	deck, err := s.decks.Shared(ctx, token)
	if err != nil {
		return nil, ImageInfo{}, err
	}

	return s.cards.OpenImage(ctx, deck.ID, cardID)
}

func (s *Service) Authors(ctx context.Context, ids []uuid.UUID) ([]Author, error) {
	if len(ids) == 0 {
		return []Author{}, nil
	}

	if len(ids) > MaxAuthorIDs {
		return nil, &ValidationError{Message: fmt.Sprintf("at most %d ids per request", MaxAuthorIDs)}
	}

	found, err := s.authors.Lookup(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("look up authors: %w", err)
	}

	out := make([]Author, 0, len(found))
	for _, id := range ids {
		if author, ok := found[id]; ok {
			out = append(out, author)
		}
	}

	return out, nil
}

func (s *Service) detail(ctx context.Context, deck Deck, access Access) (Detail, error) {
	cards, err := s.cards.List(ctx, deck.ID)
	if err != nil {
		return Detail{}, fmt.Errorf("list cards of deck %s: %w", deck.ID, err)
	}

	authors := s.lookup(ctx, deck)

	detail := Detail{Summary: summarize(deck, access, len(cards), authors), Cards: cards}
	if len(cards) > PreviewCards {
		detail.Cards = cards[:PreviewCards]
		detail.Truncated = true
	}

	return detail, nil
}

func (s *Service) copy(ctx context.Context, userID uuid.UUID, source Deck) (_ Copied, err error) {
	ctx, span := tracer.Start(ctx, "registry.Copy",
		trace.WithAttributes(attribute.String("mneme.source_deck_id", source.ID.String())))
	defer func() { telemetry.End(span, err) }()

	deckID, err := s.decks.CreateCopy(ctx, userID, source)
	if err != nil {
		return Copied{}, fmt.Errorf("create deck copy: %w", err)
	}

	cards, err := s.cards.Copy(ctx, source.ID, userID, deckID)
	if err != nil {
		if cleanupErr := s.decks.Delete(context.WithoutCancel(ctx), userID, deckID); cleanupErr != nil {
			slog.WarnContext(ctx, "half-copied deck left behind", "deck_id", deckID.String(), "err", cleanupErr)
		}

		return Copied{}, fmt.Errorf("copy cards: %w", err)
	}

	if err := s.decks.CountCopy(ctx, source.ID); err != nil {
		slog.WarnContext(ctx, "copy not counted", "deck_id", source.ID.String(), "err", err)
	}

	slog.InfoContext(ctx, "deck copied",
		"source_deck_id", source.ID.String(), "deck_id", deckID.String(), "cards", cards)

	return Copied{DeckID: deckID, Cards: cards}, nil
}

func (s *Service) lookup(ctx context.Context, decks ...Deck) map[uuid.UUID]Author {
	var ids []uuid.UUID
	for _, deck := range decks {
		ids = append(ids, deck.OwnerID)
		if deck.Origin != nil {
			ids = append(ids, deck.Origin.AuthorID)
		}
	}

	slices.SortFunc(ids, func(a, b uuid.UUID) int { return a.Compare(b) })

	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return nil
	}

	authors, err := s.authors.Lookup(ctx, ids)
	if err != nil {
		slog.WarnContext(ctx, "authors unavailable", "err", err)
		return nil
	}

	return authors
}

func summarize(deck Deck, access Access, cards int, authors map[uuid.UUID]Author) Summary {
	summary := Summary{Deck: deck, Access: access, Cards: cards}
	if author, ok := authors[deck.OwnerID]; ok {
		summary.Author = &author
	}

	if deck.Origin != nil {
		if author, ok := authors[deck.Origin.AuthorID]; ok {
			summary.OriginAuthor = &author
		}
	}

	return summary
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
