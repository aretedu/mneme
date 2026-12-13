package app

import (
	"errors"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
	accountsconfig "github.com/aretedu/mneme-users/internal/accounts/config"
	agentsconfig "github.com/aretedu/mneme-users/internal/agents/config"
	identityconfig "github.com/aretedu/mneme-users/internal/identity/config"
)

const serviceName = "mneme-users"

type Config struct {
	service.Base

	GRPC      grpcx.ServerConfig    `envPrefix:"GRPC_"`
	Cards     service.Client        `envPrefix:"CARDS_"`
	Drive     service.Client        `envPrefix:"DRIVE_"`
	Assistant service.Client        `envPrefix:"ASSISTANT_"`
	Billing   service.Client        `envPrefix:"BILLING_"`
	Accounts  accountsconfig.Config `envPrefix:"ACCOUNTS_"`
	Identity  identityconfig.Config `envPrefix:"IDENTITY_"`
	Agents    agentsconfig.Config   `envPrefix:"AGENTS_"`
	Audit     audit.Config          `envPrefix:"AUDIT_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, nil)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Cards.Validate("cards"),
		c.Drive.Validate("drive"),
		c.Assistant.Validate("assistant"),
		c.Billing.Validate("billing"),
		c.Accounts.Validate(),
		c.Identity.Validate(),
		c.Agents.Validate(),
		c.Audit.Validate(),
	)
}
