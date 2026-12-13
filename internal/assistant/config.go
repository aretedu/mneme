package assistant

import (
	"errors"

	conciergeconfig "github.com/aretedu/mneme/internal/assistant/concierge/config"
	usageconfig "github.com/aretedu/mneme/internal/assistant/usage/config"
)

type Config struct {
	Concierge conciergeconfig.Config `envPrefix:"CONCIERGE_"`
	Usage     usageconfig.Config     `envPrefix:"USAGE_"`
}

func (c Config) Validate() error {
	return errors.Join(c.Concierge.Validate(), c.Usage.Validate())
}
