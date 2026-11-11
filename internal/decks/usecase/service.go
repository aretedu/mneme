package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/decks"

var (
	tracer       = telemetry.Tracer(instrumentation)
	decksCreated = telemetry.Counter(instrumentation, "mneme.decks.created", "{deck}", "Decks created")
	decksDeleted = telemetry.Counter(instrumentation, "mneme.decks.deleted", "{deck}", "Decks deleted")
)

type Service struct {
	repo        Repository
	clock       Clock
	deleteHooks []DeleteHook
}

var _ Decks = (*Service)(nil)

func NewService(repo Repository, clock Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in DeckInput) (domain.Deck, error) {
	deck, err := domain.NewDeck(uuid.NewV7(), userID, in.Name, in.Description, s.now())
	if err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Insert(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("insert deck: %w", err)
	}
	decksCreated.Add(ctx, 1)
	return deck, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}
	return deck, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error) {
	decks, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list decks: %w", err)
	}
	return decks, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in DeckInput) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}

	if err := deck.Edit(in.Name, in.Description, s.now()); err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}
	return deck, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "decks.Delete", trace.WithAttributes(attribute.String("mneme.deck_id", id.String())))
	defer func() { telemetry.End(span, err) }()

	if _, err := s.repo.Get(ctx, userID, id); err != nil {
		return fmt.Errorf("get deck %s: %w", id, err)
	}

	for _, hook := range s.deleteHooks {
		if err := hook(ctx, userID, id); err != nil {
			return fmt.Errorf("release deck %s: %w", id, err)
		}
	}

	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete deck %s: %w", id, err)
	}
	decksDeleted.Add(ctx, 1)
	slog.InfoContext(ctx, "deck deleted", "deck_id", id.String())
	return nil
}

func (s *Service) Exists(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	ok, err := s.repo.Exists(ctx, userID, id)
	if err != nil {
		return false, fmt.Errorf("check deck %s: %w", id, err)
	}
	return ok, nil
}
