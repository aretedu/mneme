package app

import (
	"errors"

	journalconfig "github.com/aretedu/mneme-admin/internal/journal/config"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-admin"

var defaults = map[string]string{}

type Config struct {
	service.Base

	Journal   journalconfig.Config `envPrefix:"JOURNAL_"`
	Users     service.Client       `envPrefix:"USERS_"`
	Cards     service.Client       `envPrefix:"CARDS_"`
	Drive     service.Client       `envPrefix:"DRIVE_"`
	Billing   service.Client       `envPrefix:"BILLING_"`
	Assistant service.Client       `envPrefix:"ASSISTANT_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.Journal.Validate(),
		c.Users.Validate("users"),
		c.Cards.Validate("cards"),
		c.Drive.Validate("drive"),
		c.Billing.Validate("billing"),
		c.Assistant.Validate("assistant"),
	)
}
