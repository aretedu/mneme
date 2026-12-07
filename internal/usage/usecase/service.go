package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-assistant/internal/usage/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-assistant/internal/usage"

var (
	spentMicros = telemetry.Counter(instrumentation, "mneme.ai.cost", "u$",
		"Model cost charged to people, in micro-dollars, by model")
	refusals = telemetry.Counter(instrumentation, "mneme.ai.budget_refusals", "{request}",
		"AI requests refused because the daily budget is used up")
)

type Repository interface {
	Add(ctx context.Context, userID uuid.UUID, day time.Time, micros int64) error
	Spent(ctx context.Context, userID uuid.UUID, day time.Time) (int64, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
	DeleteBefore(ctx context.Context, day time.Time) (int, error)
}

type Budget func(ctx context.Context, userID uuid.UUID) int64

type Service struct {
	repo         Repository
	prices       domain.Prices
	budget       Budget
	now          func() time.Time
	writeTimeout time.Duration

	mu      sync.Mutex
	unknown map[string]bool
}

func NewService(repo Repository, prices domain.Prices, budget Budget, now func() time.Time) *Service {
	return &Service{
		repo: repo, prices: prices, budget: budget, now: now, writeTimeout: 5 * time.Second,
		unknown: map[string]bool{},
	}
}

type userKey struct{}

func WithUser(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey{}, userID)
}

func UserFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userKey{}).(uuid.UUID)
	return id, ok
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID) (domain.Status, error) {
	now := s.now()
	day := domain.Day(now)

	spent, err := s.repo.Spent(ctx, userID, day)
	if err != nil {
		return domain.Status{}, err
	}

	return domain.NewStatus(spent, s.budget(ctx, userID), day.AddDate(0, 0, 1)), nil
}

func (s *Service) Begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error) {
	status, err := s.Status(ctx, userID)
	if err != nil {
		return ctx, false, err
	}

	if status.Exhausted {
		refusals.Add(ctx, 1)
		return ctx, false, nil
	}

	return WithUser(ctx, userID), true, nil
}

func (s *Service) Charge(ctx context.Context, model string, input, output int) {
	userID, ok := UserFrom(ctx)
	if !ok {
		return
	}

	price, known := s.prices.For(model)
	if !known {
		s.warnUnknown(ctx, model)
	}

	micros := price.Micros(input, output)
	if micros <= 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.writeTimeout)
	defer cancel()

	if err := s.repo.Add(ctx, userID, domain.Day(s.now()), micros); err != nil {
		slog.WarnContext(ctx, "ai usage not recorded", "user_id", userID, "model", model, "micros", micros, "err", err)
		return
	}

	spentMicros.Add(ctx, micros, metric.WithAttributes(attribute.String("mneme.model", model)))
	slog.DebugContext(ctx, "ai usage charged", "user_id", userID, "model", model, "input_tokens", input,
		"output_tokens", output, "micros", micros)
}

func (s *Service) warnUnknown(ctx context.Context, model string) {
	s.mu.Lock()
	seen := s.unknown[model]
	s.unknown[model] = true
	s.mu.Unlock()

	if !seen {
		slog.WarnContext(ctx, "no price for model, charging the fallback price", "model", model)
	}
}

func (s *Service) Cleanup(ctx context.Context, keep time.Duration) (int, error) {
	n, err := s.repo.DeleteBefore(ctx, domain.Day(s.now().Add(-keep)))
	if err != nil {
		return 0, fmt.Errorf("delete old ai usage: %w", err)
	}

	return n, nil
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete ai usage: %w", err)
	}

	return n, nil
}
