package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/cards"

var (
	tracer       = telemetry.Tracer(instrumentation)
	cardsCreated = telemetry.Counter(instrumentation, "mneme.cards.created", "{card}", "Cards created")
	cardsDeleted = telemetry.Counter(instrumentation, "mneme.cards.deleted", "{card}", "Cards deleted, alone or with their deck")
)

type Service struct {
	repo        Repository
	decks       Decks
	clock       Clock
	deleteHooks []DeleteHook
}

var _ Cards = (*Service)(nil)

func NewService(repo Repository, decks Decks, clock Clock) *Service {
	return &Service{repo: repo, decks: decks, clock: clock}
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := domain.NewCard(uuid.NewV7(), userID, in.DeckID, in.Title, in.Content, s.now())
	if err != nil {
		return domain.Card{}, err
	}
	if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
		return domain.Card{}, err
	}

	if err := s.repo.Insert(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("insert card: %w", err)
	}
	cardsCreated.Add(ctx, 1)
	return card, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}
	return card, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error) {
	cards, err := s.repo.List(ctx, userID, filter)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	return cards, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}
	previousDeck := card.DeckID

	if err := card.Edit(in.DeckID, in.Title, in.Content, s.now()); err != nil {
		return domain.Card{}, err
	}
	if card.DeckID != previousDeck {
		if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
			return domain.Card{}, err
		}
	}

	if err := s.repo.Update(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("update card %s: %w", id, err)
	}
	return card, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.runDeleteHooks(ctx, userID, []uuid.UUID{id}); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete card %s: %w", id, err)
	}
	cardsDeleted.Add(ctx, 1, metric.WithAttributes(attribute.Bool("mneme.with_deck", false)))
	slog.InfoContext(ctx, "card deleted", "card_id", id.String())
	return nil
}

func (s *Service) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "cards.DeleteByDeck", trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
	defer func() { telemetry.End(span, err) }()

	ids, err := s.repo.ListIDsByDeck(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("list cards of deck %s: %w", deckID, err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := s.runDeleteHooks(ctx, userID, ids); err != nil {
		return err
	}
	if err := s.repo.DeleteByDeck(ctx, userID, deckID); err != nil {
		return fmt.Errorf("delete cards of deck %s: %w", deckID, err)
	}
	span.SetAttributes(attribute.Int("mneme.cards", len(ids)))
	cardsDeleted.Add(ctx, int64(len(ids)), metric.WithAttributes(attribute.Bool("mneme.with_deck", true)))
	slog.InfoContext(ctx, "deck cards deleted", "deck_id", deckID.String(), "cards", len(ids))
	return nil
}

func (s *Service) requireDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	ok, err := s.decks.Exists(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("check deck %s: %w", deckID, err)
	}
	if !ok {
		return &domain.ValidationError{Message: "deck not found"}
	}
	return nil
}

func (s *Service) runDeleteHooks(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	for _, hook := range s.deleteHooks {
		if err := hook(ctx, userID, ids); err != nil {
			return fmt.Errorf("release cards: %w", err)
		}
	}
	return nil
}
