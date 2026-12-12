package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	filesconfig "github.com/aretedu/mneme-drive/internal/files/config"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/objectstore"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-drive"

var defaults = map[string]string{"MNEME_HTTP_WRITE_TIMEOUT": "60s"}

type Config struct {
	service.Base

	GRPC    grpcx.ServerConfig `envPrefix:"GRPC_"`
	Storage objectstore.Config `envPrefix:"STORAGE_"`
	Owners  OwnersConfig       `envPrefix:"OWNERS_"`
	Billing service.Client     `envPrefix:"BILLING_"`
	Files   filesconfig.Config `envPrefix:"FILES_"`
	Audit   audit.Config       `envPrefix:"AUDIT_"`
}

type OwnersConfig struct {
	Targets map[string]string `env:"GRPC_TARGETS,required,notEmpty" envSeparator:"," envKeyValSeparator:"="`
	Timeout time.Duration     `env:"TIMEOUT" envDefault:"5s"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Storage.Validate(),
		c.Owners.Validate(),
		c.Billing.Validate("billing"),
		c.Files.Validate(),
		c.Audit.Validate(),
	)
}

func (c OwnersConfig) Services() []string {
	return slices.Sorted(maps.Keys(c.Targets))
}

func (c OwnersConfig) Validate() error {
	var errs []error
	if len(c.Targets) == 0 {
		errs = append(errs, errors.New("at least one service=target pair is required"))
	}

	for service, target := range c.Targets {
		if !domain.ValidService(service) {
			errs = append(errs, fmt.Errorf("service name %q must be 1-32 characters of a-z, 0-9 and -", service))
		}

		if strings.TrimSpace(target) == "" {
			errs = append(errs, fmt.Errorf("service %q has no grpc target", service))
		}
	}

	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("owners config: %w", err)
	}

	return nil
}
