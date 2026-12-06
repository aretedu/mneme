package config

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
)

type Config struct {
	DatabaseURL     string        `env:"DATABASE_URL,required,notEmpty"`
	JevAPIKey       string        `env:"JEV_API_KEY"`
	JevModel        string        `env:"JEV_MODEL" envDefault:"jev-1.14.0"`
	JevEndpoint     string        `env:"JEV_ENDPOINT" envDefault:"https://api.typesafe.ai"`
	JevTimeout      time.Duration `env:"JEV_TIMEOUT" envDefault:"8s"`
	AnthropicAPIKey string        `env:"ANTHROPIC_API_KEY"`
	ClaudeModel     string        `env:"CLAUDE_MODEL" envDefault:"claude-haiku-5-5"`
	ClaudeEffort    string        `env:"CLAUDE_EFFORT" envDefault:"medium"`
	ClaudeTimeout   time.Duration `env:"CLAUDE_TIMEOUT" envDefault:"120s"`
	ClaudeMaxSteps  int           `env:"CLAUDE_MAX_STEPS" envDefault:"10"`
	ClaudeMaxTokens int           `env:"CLAUDE_MAX_TOKENS" envDefault:"16000"`
	StrongModel     string        `env:"CLAUDE_STRONG_MODEL" envDefault:"claude-sonnet-5-5"`
	RouteMin        float64       `env:"ROUTE_MIN" envDefault:"0.70"`
	RouteMargin     float64       `env:"ROUTE_MARGIN" envDefault:"0.20"`
	NoiseMin        float64       `env:"NOISE_MIN" envDefault:"0.85"`
	NoiseAboutMax   float64       `env:"NOISE_ABOUT_MAX" envDefault:"0.25"`
	AboutRealMin    float64       `env:"ABOUT_REAL_MIN" envDefault:"0.50"`
	TargetMin       float64       `env:"TARGET_MIN" envDefault:"0.40"`
	SocialMin       float64       `env:"SOCIAL_MIN" envDefault:"0.70"`
	SignalMin       float64       `env:"SIGNAL_MIN" envDefault:"0.80"`
	SignalMax       float64       `env:"SIGNAL_MAX" envDefault:"0.30"`
	InjectionMin    float64       `env:"INJECTION_MIN" envDefault:"0.70"`
	ConfirmMin      float64       `env:"CONFIRM_MIN" envDefault:"0.85"`
	IntentMin       float64       `env:"INTENT_MIN" envDefault:"0.75"`
	DeckMin         float64       `env:"DECK_MIN" envDefault:"0.70"`
	NamedMin        float64       `env:"NAMED_MIN" envDefault:"0.60"`
	HelpMin         float64       `env:"HELP_MIN" envDefault:"0.70"`
	HelpFitsMin     float64       `env:"HELP_FITS_MIN" envDefault:"0.70"`
	DuplicateMin    float64       `env:"DUPLICATE_MIN" envDefault:"0.80"`
	SameMin         float64       `env:"SAME_MIN" envDefault:"0.75"`
	GateMin         float64       `env:"GATE_MIN" envDefault:"0.70"`
	GateMax         float64       `env:"GATE_MAX" envDefault:"0.30"`
	CallMin         float64       `env:"CALL_MIN" envDefault:"0.60"`
	CallMax         float64       `env:"CALL_MAX" envDefault:"0.30"`
	RetryMin        float64       `env:"RETRY_MIN" envDefault:"0.60"`
	DailyLimit      int           `env:"DAILY_LIMIT" envDefault:"100"`
	MaxText         int           `env:"MAX_TEXT" envDefault:"2000"`
	MaxBodyBytes    int64         `env:"MAX_BODY_BYTES" envDefault:"65536"`
	HistoryTurns    int           `env:"HISTORY_TURNS" envDefault:"8"`
	ConversationTTL time.Duration `env:"CONVERSATION_TTL" envDefault:"24h"`
	ActionTTL       time.Duration `env:"ACTION_TTL" envDefault:"10m"`
	Retention       time.Duration `env:"RETENTION" envDefault:"2160h"`
	CleanupEvery    time.Duration `env:"CLEANUP_EVERY" envDefault:"1h"`
	DeveloperIDs    []string      `env:"DEVELOPER_IDS" envSeparator:","`
	WebhookURL      string        `env:"WEBHOOK_URL"`
	WebhookFormat   string        `env:"WEBHOOK_FORMAT" envDefault:"text"`
	WebhookTimeout  time.Duration `env:"WEBHOOK_TIMEOUT" envDefault:"5s"`
}

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

func (c Config) Thresholds() domain.Thresholds {
	return domain.Thresholds{
		RouteMin: c.RouteMin, Margin: c.RouteMargin, NoiseMin: c.NoiseMin,
		NoiseAboutMax: c.NoiseAboutMax, AboutRealMin: c.AboutRealMin, TargetMin: c.TargetMin,
		SocialMin: c.SocialMin, SignalMin: c.SignalMin, SignalMax: c.SignalMax, InjectionMin: c.InjectionMin, ConfirmMin: c.ConfirmMin,
		IntentMin: c.IntentMin, DeckMin: c.DeckMin, NamedMin: c.NamedMin, HelpMin: c.HelpMin, HelpFitsMin: c.HelpFitsMin,
		DuplicateMin: c.DuplicateMin, SameMin: c.SameMin, GateMin: c.GateMin, GateMax: c.GateMax, CallMin: c.CallMin, CallMax: c.CallMax, RetryMin: c.RetryMin,
	}
}

func (c Config) Developers() (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	for _, raw := range c.DeveloperIDs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("developer id %q is not a uuid", raw)
		}
		out[id] = true
	}
	return out, nil
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}
	if err := c.Thresholds().Validate(); err != nil {
		errs = append(errs, err)
	}
	if !validURL(c.JevEndpoint) {
		errs = append(errs, errors.New("jev endpoint must be an http(s) url"))
	}
	if strings.TrimSpace(c.JevModel) == "" || strings.TrimSpace(c.ClaudeModel) == "" {
		errs = append(errs, errors.New("model names are required"))
	}
	if !slices.Contains(efforts, c.ClaudeEffort) {
		errs = append(errs, errors.New("claude effort must be low, medium, high, xhigh or max"))
	}
	if c.JevTimeout <= 0 || c.ClaudeTimeout <= 0 || c.ConversationTTL <= 0 || c.ActionTTL <= 0 || c.Retention <= 0 || c.CleanupEvery <= 0 || c.WebhookTimeout <= 0 {
		errs = append(errs, errors.New("durations must be positive"))
	}
	if c.ClaudeMaxSteps <= 0 || c.ClaudeMaxTokens <= 0 || c.DailyLimit <= 0 || c.MaxText <= 0 || c.MaxBodyBytes <= 0 || c.HistoryTurns <= 0 {
		errs = append(errs, errors.New("limits must be positive"))
	}
	if _, err := c.Developers(); err != nil {
		errs = append(errs, err)
	}
	if c.WebhookURL != "" && !validURL(c.WebhookURL) {
		errs = append(errs, errors.New("webhook url must be an http(s) url"))
	}
	if c.WebhookFormat != "text" && c.WebhookFormat != "slack" {
		errs = append(errs, errors.New("webhook format must be text or slack"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("concierge config: %w", err)
	}
	return nil
}
