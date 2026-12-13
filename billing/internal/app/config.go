package app

import (
	"errors"

	subscriptionsconfig "github.com/aretedu/mneme-billing/internal/subscriptions/config"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-billing"

var defaults = map[string]string{
	"MNEME_SUBSCRIPTIONS_FREE_STORAGE_BYTES":   "134217728",
	"MNEME_SUBSCRIPTIONS_FREE_AI_DAILY_MICROS": "10000",
	"MNEME_SUBSCRIPTIONS_PLUS_STORAGE_BYTES":   "2147483648",
	"MNEME_SUBSCRIPTIONS_PLUS_AI_DAILY_MICROS": "30000",
	"MNEME_SUBSCRIPTIONS_PLUS_PRICE_MONTH":     "100",
	"MNEME_SUBSCRIPTIONS_PLUS_PRICE_YEAR":      "1000",
	"MNEME_SUBSCRIPTIONS_PRO_STORAGE_BYTES":    "10737418240",
	"MNEME_SUBSCRIPTIONS_PRO_AI_DAILY_MICROS":  "100000",
	"MNEME_SUBSCRIPTIONS_PRO_PRICE_MONTH":      "500",
	"MNEME_SUBSCRIPTIONS_PRO_PRICE_YEAR":       "5000",
}

type Config struct {
	service.Base

	GRPC          grpcx.ServerConfig         `envPrefix:"GRPC_"`
	Subscriptions subscriptionsconfig.Config `envPrefix:"SUBSCRIPTIONS_"`
	Audit         audit.Config               `envPrefix:"AUDIT_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(c.Base.Validate(), c.GRPC.Validate(), c.Subscriptions.Validate(), c.Audit.Validate())
}
