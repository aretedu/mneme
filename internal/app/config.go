package app

import (
	"errors"
	"net/url"
	"strings"

	conciergeconfig "github.com/aretedu/mneme-assistant/internal/concierge/config"
	usageconfig "github.com/aretedu/mneme-assistant/internal/usage/config"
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
	Usage        usageconfig.Config     `envPrefix:"USAGE_"`
	PublicOrigin string                 `env:"PUBLIC_ORIGIN,required,notEmpty"`
}

type AgentConfig struct {
	ScopeHeader string `env:"SCOPE_HEADER" envDefault:"X-Agent-Scope"`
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
		c.Usage.Validate(),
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
