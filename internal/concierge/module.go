package concierge

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/aretedu/mneme-ai/claude"
	"github.com/aretedu/mneme-ai/jev"

	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/in/rest"
	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/agent"
	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/classifier"
	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/postgres"
	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/webhook"
	"github.com/aretedu/mneme-assistant/internal/concierge/config"
	"github.com/aretedu/mneme-assistant/internal/concierge/help"
	"github.com/aretedu/mneme-assistant/internal/concierge/replies"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
)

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
	Allowance   usecase.Allowance
	Decks       usecase.Decks
	StrongRetry bool
}

type deckList struct {
	decks agent.Decks
}

func (d deckList) ListDecks(ctx context.Context, userID uuid.UUID) ([]usecase.DeckRef, error) {
	decks, err := d.decks.ListDecks(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]usecase.DeckRef, 0, len(decks))
	for _, x := range decks {
		out = append(out, usecase.DeckRef{ID: x.ID, Name: x.Name, Cards: x.Cards, Locked: x.Locked})
	}
	return out, nil
}

func New(cfg config.Config, db postgres.Querier, decks agent.Decks, guide, origin string, allowance usecase.Allowance) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	ports := Ports{Repository: postgres.NewRepository(db), Clock: time.Now, IDs: uuid.NewV7, Allowance: allowance, Decks: deckList{decks: decks}}
	if cfg.JevAPIKey != "" {
		ports.Classifier = classifier.New(jev.New(jev.Config{Endpoint: cfg.JevEndpoint, APIKey: cfg.JevAPIKey, Model: cfg.JevModel, Timeout: cfg.JevTimeout}), time.Now)
	}
	if cfg.AnthropicAPIKey != "" {
		model := claude.New(claude.Config{APIKey: cfg.AnthropicAPIKey, Model: cfg.ClaudeModel, Effort: cfg.ClaudeEffort, Timeout: cfg.ClaudeTimeout, Retries: 1})
		actor := agent.New(model, decks, guide, cfg.ClaudeMaxSteps).WithMaxTokens(cfg.ClaudeMaxTokens)
		if cfg.StrongModel != "" {
			actor.WithStrong(claude.New(claude.Config{APIKey: cfg.AnthropicAPIKey, Model: cfg.StrongModel, Effort: cfg.ClaudeEffort, Timeout: cfg.ClaudeTimeout, Retries: 1}))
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
	developers, err := cfg.Developers()
	if err != nil {
		return nil, err
	}
	book, err := replies.Ukrainian()
	if err != nil {
		return nil, err
	}
	articles, err := help.Ukrainian()
	if err != nil {
		return nil, err
	}
	service := usecase.NewService(p.Repository, p.Classifier, p.Actor, p.Notifier, book, p.Clock, p.IDs, usecase.Settings{
		Thresholds: cfg.Thresholds(), DailyLimit: cfg.DailyLimit, Allowance: p.Allowance, MaxText: cfg.MaxText, HistoryTurns: cfg.HistoryTurns,
		ConversationTTL: cfg.ConversationTTL, ActionTTL: cfg.ActionTTL, Retention: cfg.Retention, Developers: developers, StrongRetry: p.StrongRetry && p.Classifier != nil,
	}).WithHelp(articles)
	if p.Decks != nil {
		service.WithDecks(p.Decks)
	}
	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes), every: cfg.CleanupEvery}, nil
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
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
