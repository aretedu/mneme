package concierge

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/in/rest"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/agent"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/classifier"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/webhook"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/wiki"
	"github.com/aretedu/mneme/internal/assistant/concierge/config"
	"github.com/aretedu/mneme/internal/assistant/concierge/help"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/ai/claude"
	"github.com/aretedu/mneme/kit/ai/jev"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/fetch"
)

const (
	lookupBytes = 512 << 10
	lookupAgent = "mneme-assistant/1.0"
)

func userAgent(origin string) string {
	if origin == "" {
		return lookupAgent
	}

	return lookupAgent + " (+" + origin + ")"
}

func catalog(b *help.Book) string {
	var out strings.Builder

	for _, a := range b.All() {
		fmt.Fprintf(&out, "- %s: %s\n", a.Title, a.Answer)
	}

	return out.String()
}

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
	every   time.Duration
}

type Ports struct {
	Repository  usecase.Repository
	Classifier  usecase.Classifier
	Actor       usecase.Actor
	Notifier    usecase.Notifier
	Clock       usecase.Clock
	IDs         usecase.IDs
	Budget      usecase.Budget
	StrongRetry bool
}

type Meter interface {
	Classifier(next ai.Classifier, model string) ai.Classifier
	Agent(next ai.Agent, model string) ai.Agent
}

type passThrough struct{}

func (passThrough) Classifier(next ai.Classifier, _ string) ai.Classifier { return next }

func (passThrough) Agent(next ai.Agent, _ string) ai.Agent { return next }

func New(
	cfg config.Config, db postgres.Querier, decks agent.Decks, learning deckops.Learning, guide, origin string,
	budget usecase.Budget, meter Meter,
) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	if meter == nil {
		meter = passThrough{}
	}

	ports := Ports{Repository: postgres.NewRepository(db), Clock: time.Now, IDs: uuid.NewV7, Budget: budget}

	if cfg.JevAPIKey != "" {
		jevClient := meter.Classifier(jev.New(jev.Config{
			Endpoint: cfg.JevEndpoint, APIKey: cfg.JevAPIKey,
			Model: cfg.JevModel, Timeout: cfg.JevTimeout,
		}), cfg.JevModel)
		ports.Classifier = classifier.New(jevClient, time.Now)
	}

	if cfg.AnthropicAPIKey != "" {
		model := meter.Agent(claude.New(claude.Config{
			APIKey: cfg.AnthropicAPIKey, Model: cfg.ClaudeModel,
			Effort: cfg.ClaudeEffort, Timeout: cfg.ClaudeTimeout, Retries: 1,
		}), cfg.ClaudeModel)

		articles, err := help.Ukrainian()
		if err != nil {
			return nil, err
		}

		actor := agent.New(model, decks, guide, cfg.ClaudeMaxSteps).WithMaxTokens(cfg.ClaudeMaxTokens).
			WithHelp(catalog(articles)).WithLearning(learning)
		if cfg.Lookup {
			actor.WithEncyclopedia(wiki.New(fetch.New(fetch.Options{
				Timeout: cfg.LookupTimeout, MaxBytes: lookupBytes, MaxRedirects: 2, UserAgent: userAgent(origin),
			})))
		}

		if cfg.StrongModel != "" {
			actor.WithStrong(meter.Agent(claude.New(claude.Config{
				APIKey: cfg.AnthropicAPIKey, Model: cfg.StrongModel,
				Effort: cfg.ClaudeEffort, Timeout: cfg.ClaudeTimeout, Retries: 1,
			}), cfg.StrongModel))
			ports.StrongRetry = true
		}

		if ports.Classifier != nil {
			actor.WithChecker(usecase.CallGate{Classifier: ports.Classifier, Thresholds: cfg.Thresholds()})
		}

		ports.Actor = actor
	}

	if cfg.WebhookURL != "" {
		ports.Notifier = webhook.New(cfg.WebhookURL, webhook.Format(cfg.WebhookFormat), origin, cfg.WebhookTimeout)
	}

	return NewWith(cfg, ports)
}

func NewWith(cfg config.Config, p Ports) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	book, err := replies.Ukrainian()
	if err != nil {
		return nil, err
	}

	service := usecase.NewService(p.Repository, p.Classifier, p.Actor, p.Notifier, book, p.Clock, p.IDs,
		usecase.Settings{
			Thresholds: cfg.Thresholds(), Budget: p.Budget, MaxText: cfg.MaxText, HistoryTurns: cfg.HistoryTurns,
			ConversationTTL: cfg.ConversationTTL, ActionTTL: cfg.ActionTTL, Retention: cfg.Retention,
			StrongRetry: p.StrongRetry && p.Classifier != nil,
		})

	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes), every: cfg.CleanupEvery}, nil
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return m.service.DeleteUserData(ctx, userID)
}

func (m *Module) Run(ctx context.Context) error {
	ticker := time.NewTicker(m.every)
	defer ticker.Stop()

	for {
		n, err := m.service.Cleanup(ctx)
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "concierge cleanup failed", "err", err)
		} else if n > 0 {
			slog.InfoContext(ctx, "old conversations deleted", "count", n)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
