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

	"github.com/aretedu/mneme/internal/assistant/usage/domain"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/assistant/usage"

var (
	spentMicros = telemetry.Counter(instrumentation, "mneme.ai.cost", "u$",
		"Model cost charged to people, in micro-dollars, by model")
	refusals = telemetry.Counter(instrumentation, "mneme.ai.budget_refusals", "{request}",
		"AI requests refused because a daily budget is used up, by scope: user or total")
)

type Repository interface {
	Add(ctx context.Context, userID uuid.UUID, day time.Time, micros int64) error
	Spent(ctx context.Context, userID uuid.UUID, day time.Time) (int64, error)
	Total(ctx context.Context, day time.Time) (int64, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
	DeleteBefore(ctx context.Context, day time.Time) (int, error)
	AddCall(ctx context.Context, c domain.Call) error
	Calls(ctx context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.Call, error)
	Days(ctx context.Context, userID uuid.UUID, since time.Time) ([]domain.DayUsage, error)
	Tokens(ctx context.Context, userID uuid.UUID, since time.Time) (domain.Tokens, error)
	ResetDay(ctx context.Context, userID uuid.UUID, day time.Time) (int, error)
	DeleteCallsBefore(ctx context.Context, at time.Time) (int, error)
}

const (
	FeatureChat = "chat"
	FeatureJev  = "jev"

	scopeUser  = "user"
	scopeTotal = "total"

	maxCalls     = 200
	defaultCalls = 50
	maxDays      = 90
)

type Budget func(ctx context.Context, userID uuid.UUID) int64

type Service struct {
	repo         Repository
	prices       domain.Prices
	budget       Budget
	total        int64
	now          func() time.Time
	writeTimeout time.Duration
	audit        audit.Recorder

	mu      sync.Mutex
	unknown map[string]bool
}

func NewService(
	repo Repository, prices domain.Prices, budget Budget, total int64, now func() time.Time,
) *Service {
	return &Service{
		repo: repo, prices: prices, budget: budget, total: total, now: now, writeTimeout: 5 * time.Second,
		unknown: map[string]bool{}, audit: audit.Discard,
	}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	if recorder != nil {
		s.audit = recorder
	}
}

type featureKey struct{}

func WithFeature(ctx context.Context, feature string) context.Context {
	return context.WithValue(ctx, featureKey{}, feature)
}

func FeatureFrom(ctx context.Context, fallback string) string {
	if feature, ok := ctx.Value(featureKey{}).(string); ok && feature != "" {
		return feature
	}

	return fallback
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
	status, _, err := s.status(ctx, userID)
	return status, err
}

func (s *Service) status(ctx context.Context, userID uuid.UUID) (domain.Status, string, error) {
	day := domain.Day(s.now())

	spent, err := s.repo.Spent(ctx, userID, day)
	if err != nil {
		return domain.Status{}, "", err
	}

	status := domain.NewStatus(spent, s.budget(ctx, userID), day.AddDate(0, 0, 1))
	if status.Exhausted {
		return status, scopeUser, nil
	}

	total, err := s.repo.Total(ctx, day)
	if err != nil {
		return domain.Status{}, "", err
	}

	if total >= s.total {
		status.Exhausted = true
		return status, scopeTotal, nil
	}

	return status, "", nil
}

func (s *Service) Begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error) {
	status, scope, err := s.status(ctx, userID)
	if err != nil {
		return ctx, false, err
	}

	if status.Exhausted {
		refusals.Add(ctx, 1, metric.WithAttributes(attribute.String("scope", scope)))

		if scope == scopeTotal {
			slog.WarnContext(ctx, "ai request refused: the daily total is used up", "total_micros", s.total)
		}

		return ctx, false, nil
	}

	return WithUser(ctx, userID), true, nil
}

func (s *Service) Charge(ctx context.Context, model string, spend domain.Spend) {
	userID, ok := UserFrom(ctx)
	if !ok {
		return
	}

	price, known := s.prices.For(model)
	if !known {
		s.warnUnknown(ctx, model)
	}

	input, output := spend.InputTotal(), max(spend.Output, 0)

	micros := price.Micros(spend)
	if micros <= 0 && input <= 0 && output <= 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.writeTimeout)
	defer cancel()

	if err := s.repo.AddCall(ctx, domain.Call{
		ID: uuid.NewV7(), UserID: userID, At: s.now().UTC(), Model: model, Feature: FeatureFrom(ctx, FeatureChat),
		InputTokens: input, OutputTokens: output, Micros: max(micros, 0),
	}); err != nil {
		slog.WarnContext(ctx, "ai call not recorded", "user_id", userID, "model", model, "err", err)
	}

	if micros <= 0 {
		return
	}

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

func (s *Service) Cleanup(ctx context.Context, keep, keepCalls time.Duration) (int, error) {
	n, err := s.repo.DeleteBefore(ctx, domain.Day(s.now().Add(-keep)))
	if err != nil {
		return 0, fmt.Errorf("delete old ai usage: %w", err)
	}

	calls, err := s.repo.DeleteCallsBefore(ctx, s.now().Add(-keepCalls))
	if err != nil {
		return n, err
	}

	return n + calls, nil
}

type Report struct {
	Days       []domain.DayUsage
	Today      int64
	DailyLimit int64
	Tokens     domain.Tokens
}

func (s *Service) Report(ctx context.Context, userID uuid.UUID, days int) (Report, error) {
	if days <= 0 || days > maxDays {
		days = 30
	}

	now := s.now()
	today := domain.Day(now)

	list, err := s.repo.Days(ctx, userID, today.AddDate(0, 0, 1-days))
	if err != nil {
		return Report{}, err
	}

	tokens, err := s.repo.Tokens(ctx, userID, now.AddDate(0, 0, -30))
	if err != nil {
		return Report{}, err
	}

	out := Report{Days: list, DailyLimit: s.budget(ctx, userID), Tokens: tokens}

	for _, day := range list {
		if day.Day.Equal(today) {
			out.Today = day.Micros
		}
	}

	return out, nil
}

func (s *Service) Calls(ctx context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.Call, error) {
	if limit <= 0 {
		limit = defaultCalls
	}

	if before.IsZero() {
		before = s.now().Add(time.Minute)
	}

	return s.repo.Calls(ctx, userID, before, min(limit, maxCalls))
}

func (s *Service) ResetToday(ctx context.Context, userID uuid.UUID) error {
	today := domain.Day(s.now())

	spent, err := s.repo.Spent(ctx, userID, today)
	if err != nil {
		return err
	}

	if _, err := s.repo.ResetDay(ctx, userID, today); err != nil {
		return err
	}

	s.audit.Record(ctx, userID, "ai_budget_reset", audit.Subject{Type: "ai_budget", ID: today.Format(time.DateOnly)},
		map[string]any{"spentMicros": spent})

	return nil
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete ai usage: %w", err)
	}

	return n, nil
}
