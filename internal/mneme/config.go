package mneme

import (
	"errors"
	"maps"

	"github.com/aretedu/mneme/internal/admin"
	"github.com/aretedu/mneme/internal/assistant"
	"github.com/aretedu/mneme/internal/billing"
	"github.com/aretedu/mneme/internal/cards"
	"github.com/aretedu/mneme/internal/drive"
	"github.com/aretedu/mneme/internal/users"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/service"
)

const serviceName = "mneme"

var defaults = map[string]string{
	"MNEME_HTTP_READ_TIMEOUT":     "15s",
	"MNEME_HTTP_WRITE_TIMEOUT":    "120s",
	"MNEME_HTTP_SHUTDOWN_TIMEOUT": "15s",
}

type Config struct {
	service.Base

	DatabaseURL string       `env:"DATABASE_URL,required,notEmpty"`
	Audit       audit.Config `envPrefix:"AUDIT_"`

	Users     users.Config
	Cards     cards.Config
	Drive     drive.Config
	Billing   billing.Config
	Assistant assistant.Config
	Admin     admin.Config
}

func LoadConfig(environment map[string]string) (Config, error) {
	merged := maps.Clone(defaults)
	maps.Copy(merged, billing.Defaults)

	return service.Load[Config](serviceName, environment, merged)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.Audit.Validate(),
		c.Users.Validate(),
		c.Cards.Validate(),
		c.Drive.Validate(),
		c.Billing.Validate(),
		c.Assistant.Validate(),
		c.Admin.Validate(),
	)
}
