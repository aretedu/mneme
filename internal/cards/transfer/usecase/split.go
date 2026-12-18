package usecase

import (
	"context"
	"fmt"
	"strconv"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/kit/telemetry"
)

const MaxSplitParts = 50

func (s *Service) Split(ctx context.Context, userID, deckID uuid.UUID, size int) (_ []Deck, err error) {
	ctx, span := tracer.Start(ctx, "transfer.Split", trace.WithAttributes(
		attribute.String("mneme.deck_id", deckID.String()), attribute.Int("mneme.split.size", size),
	))
	defer func() { telemetry.End(span, err) }()

	deck, err := s.decks.Get(ctx, userID, deckID)
	if err != nil {
		return nil, err
	}

	cards, err := s.cards.List(ctx, userID, deckID)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}

	parts, err := splitParts(len(cards), size)
	if err != nil {
		return nil, err
	}

	span.SetAttributes(attribute.Int("mneme.split.parts", parts))

	out := make([]Deck, 0, parts)

	for part := 2; part <= parts; part++ {
		chunk := cards[(part-1)*size : min(part*size, len(cards))]

		created, err := s.splitPart(ctx, userID, deck, partName(deck.Name, part, parts), chunk)
		if err != nil {
			return nil, fmt.Errorf("create part %d of %d: %w", part, parts, err)
		}

		out = append(out, created)
	}

	first, err := s.decks.Update(ctx, userID, deck.ID, partName(deck.Name, 1, parts), deck.Description)
	if err != nil {
		return nil, fmt.Errorf("rename the first part: %w", err)
	}

	first.FolderID, first.Locked = deck.FolderID, deck.Locked

	return append([]Deck{first}, out...), nil
}

func (s *Service) splitPart(ctx context.Context, userID uuid.UUID, from Deck, name string, chunk []Card) (Deck, error) {
	created, err := s.decks.Create(ctx, userID, name, from.Description, from.FolderID)
	if err != nil {
		return Deck{}, err
	}

	if from.Locked {
		if err := s.decks.SetAILock(ctx, userID, created.ID, true); err != nil {
			return Deck{}, err
		}

		created.Locked = true
	}

	if err := s.review.Copy(ctx, userID, from.ID, created.ID); err != nil {
		return Deck{}, fmt.Errorf("copy review settings: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(chunk))
	for _, card := range chunk {
		ids = append(ids, card.ID)
	}

	if _, err := s.cards.Move(ctx, userID, from.ID, created.ID, ids); err != nil {
		return Deck{}, fmt.Errorf("move cards: %w", err)
	}

	created.FolderID = from.FolderID

	return created, nil
}

func splitParts(cards, size int) (int, error) {
	if cards < 2 {
		return 0, &SplitError{Message: "a deck needs at least 2 cards to be split"}
	}

	if size < 1 || size >= cards {
		return 0, &SplitError{Message: fmt.Sprintf("part size must be between 1 and %d", cards-1)}
	}

	parts := (cards + size - 1) / size
	if parts > MaxSplitParts {
		return 0, &SplitError{Message: fmt.Sprintf("at most %d parts; choose a larger part size", MaxSplitParts)}
	}

	return parts, nil
}

func partName(name string, part, parts int) string {
	suffix := " (" + strconv.Itoa(part) + "/" + strconv.Itoa(parts) + ")"
	runes := []rune(name)

	if room := format.MaxNameRunes - len([]rune(suffix)); len(runes) > room {
		runes = runes[:room]
	}

	return string(runes) + suffix
}
