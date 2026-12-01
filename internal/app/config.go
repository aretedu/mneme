package app

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	conciergeconfig "github.com/aretedu/mneme-assistant/internal/concierge/config"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-assistant"

var defaults = map[string]string{
	"MNEME_HTTP_READ_TIMEOUT":     "15s",
	"MNEME_HTTP_WRITE_TIMEOUT":    "120s",
	"MNEME_HTTP_SHUTDOWN_TIMEOUT": "15s",
	"MNEME_CARDS_TIMEOUT":         "30s",
}

type Config struct {
	service.Base
	GRPC         grpcx.ServerConfig     `envPrefix:"GRPC_"`
	Agent        AgentConfig            `envPrefix:"AUTH_"`
	Concierge    conciergeconfig.Config `envPrefix:"CONCIERGE_"`
	Cards        service.Client         `envPrefix:"CARDS_"`
	Billing      service.Client         `envPrefix:"BILLING_"`
	Editor       EditorConfig           `envPrefix:"EDITOR_"`
	PublicOrigin string                 `env:"PUBLIC_ORIGIN,required,notEmpty"`
}

type AgentConfig struct {
	ScopeHeader string `env:"SCOPE_HEADER" envDefault:"X-Agent-Scope"`
}

type EditorConfig struct {
	GeminiAPIKey     string        `env:"GEMINI_API_KEY"`
	GeminiModel      string        `env:"GEMINI_MODEL" envDefault:"gemini-2.5-flash"`
	GeminiEndpoint   string        `env:"GEMINI_ENDPOINT" envDefault:"https://generativelanguage.googleapis.com"`
	Timeout          time.Duration `env:"TIMEOUT" envDefault:"90s"`
	DailyLimit       int           `env:"DAILY_LIMIT" envDefault:"50"`
	PerMinute        int           `env:"PER_MINUTE" envDefault:"8"`
	MaxDocumentBytes int           `env:"MAX_DOCUMENT_BYTES" envDefault:"300000"`
	MaxOutputTokens  int           `env:"MAX_OUTPUT_TOKENS" envDefault:"32768"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Agent.Validate(),
		c.Concierge.Validate(),
		c.Cards.Validate("cards"),
		c.Billing.Validate("billing"),
		c.Editor.Validate(),
		validOrigin(c.PublicOrigin),
	)
}

func validOrigin(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || (u.Path != "" && u.Path != "/") {
		return errors.New("public origin must be an http(s) origin without a path")
	}
	return nil
}

func (c AgentConfig) Validate() error {
	if strings.TrimSpace(c.ScopeHeader) == "" {
		return errors.New("auth config: scope header is required")
	}
	return nil
}

func (c EditorConfig) Validate() error {
	var errs []error
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}
	if c.DailyLimit <= 0 || c.PerMinute <= 0 || c.MaxDocumentBytes <= 0 || c.MaxOutputTokens <= 0 {
		errs = append(errs, errors.New("limits must be positive"))
	}
	if u, err := url.Parse(c.GeminiEndpoint); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		errs = append(errs, errors.New("gemini endpoint must be an http(s) url"))
	}
	if strings.TrimSpace(c.GeminiModel) == "" || strings.ContainsAny(c.GeminiModel, "/?#: ") {
		errs = append(errs, errors.New("gemini model is invalid"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("editor config: %w", err)
	}
	return nil
}
