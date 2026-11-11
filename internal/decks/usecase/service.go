package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/decks"

var (
	tracer       = telemetry.Tracer(instrumentation)
	decksCreated = telemetry.Counter(instrumentation, "mneme.decks.created", "{deck}", "Decks created")
	decksDeleted = telemetry.Counter(instrumentation, "mneme.decks.deleted", "{deck}", "Decks deleted")
	decksCopied  = telemetry.Counter(instrumentation, "mneme.decks.copied", "{deck}", "Decks copied from the registry or a share link")
	visibility   = telemetry.Counter(instrumentation, "mneme.decks.visibility_changes", "{change}", "Deck visibility changes by target visibility")
)

const (
	minShareTokenLength = 20
	maxShareTokenLength = 128
)

type Service struct {
	repo        Repository
	clock       Clock
	secret      Secrets
	deleteHooks []DeleteHook
}

var _ Decks = (*Service)(nil)

func NewService(repo Repository, clock Clock, secret Secrets) *Service {
	return &Service{repo: repo, clock: clock, secret: secret}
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

func (s *Service) SetVisibility(ctx context.Context, userID, id uuid.UUID, v domain.Visibility) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}
	if err := deck.SetVisibility(v, s.secret()+s.secret(), s.now()); err != nil {
		return domain.Deck{}, err
	}
	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}
	visibility.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.visibility", string(v))))
	slog.InfoContext(ctx, "deck visibility changed", "deck_id", id.String(), "visibility", string(v))
	return deck, nil
}

func (s *Service) RotateShareLink(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}
	if err := deck.RotateShareToken(s.secret()+s.secret(), s.now()); err != nil {
		return domain.Deck{}, err
	}
	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}
	return deck, nil
}

func (s *Service) Public(ctx context.Context, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.GetPublic(ctx, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get public deck %s: %w", id, err)
	}
	return deck, nil
}

func (s *Service) Shared(ctx context.Context, token string) (domain.Deck, error) {
	if len(token) < minShareTokenLength || len(token) > maxShareTokenLength {
		return domain.Deck{}, domain.ErrNotFound
	}
	deck, err := s.repo.GetShared(ctx, token)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get shared deck: %w", err)
	}
	return deck, nil
}

func (s *Service) ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Deck, error) {
	decks, err := s.repo.ListPublic(ctx, strings.TrimSpace(query), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list public decks: %w", err)
	}
	return decks, nil
}

func (s *Service) CreateCopy(ctx context.Context, userID uuid.UUID, source domain.Deck) (domain.Deck, error) {
	deck, err := domain.NewCopy(uuid.NewV7(), userID, source, s.now())
	if err != nil {
		return domain.Deck{}, err
	}
	if err := s.repo.Insert(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("insert deck copy: %w", err)
	}
	return deck, nil
}

func (s *Service) CountCopy(ctx context.Context, sourceID uuid.UUID) error {
	if err := s.repo.IncrementCopies(ctx, sourceID); err != nil {
		return fmt.Errorf("count copy of deck %s: %w", sourceID, err)
	}
	decksCopied.Add(ctx, 1)
	return nil
}
