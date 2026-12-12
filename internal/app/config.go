package app

import (
	"errors"

	cardsconfig "github.com/aretedu/mneme-cards/internal/cards/config"
	decksconfig "github.com/aretedu/mneme-cards/internal/decks/config"
	pluginsconfig "github.com/aretedu/mneme-cards/internal/plugins/config"
	reviewconfig "github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-cards"

var defaults = map[string]string{
	"MNEME_HTTP_WRITE_TIMEOUT": "10s",
	"MNEME_DRIVE_TIMEOUT":      "30s",
	"MNEME_USERS_TIMEOUT":      "2s",
}

type Config struct {
	service.Base

	GRPC    grpcx.ServerConfig   `envPrefix:"GRPC_"`
	Drive   service.Client       `envPrefix:"DRIVE_"`
	Users   service.Client       `envPrefix:"USERS_"`
	Cards   cardsconfig.Config   `envPrefix:"CARDS_"`
	Decks   decksconfig.Config   `envPrefix:"DECKS_"`
	Plugins pluginsconfig.Config `envPrefix:"PLUGINS_"`
	Review  reviewconfig.Config  `envPrefix:"REVIEW_"`
	Audit   audit.Config         `envPrefix:"AUDIT_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Drive.Validate("drive"),
		c.Users.Validate("users"),
		c.Cards.Validate(),
		c.Decks.Validate(),
		c.Plugins.Validate(),
		c.Review.Validate(),
		c.Audit.Validate(),
	)
}
