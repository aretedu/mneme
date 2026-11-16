package app

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/aretedu/mneme-drive/internal/files/adapter/out/objectstore"
	filesconfig "github.com/aretedu/mneme-drive/internal/files/config"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	envPrefix   = "MNEME_"
	serviceName = "mneme-drive"
)

type Config struct {
	Log       LogConfig          `envPrefix:"LOG_"`
	HTTP      HTTPConfig         `envPrefix:"HTTP_"`
	GRPC      grpcx.ServerConfig `envPrefix:"GRPC_"`
	Auth      AuthConfig         `envPrefix:"AUTH_"`
	Telemetry telemetry.Config   `envPrefix:"TELEMETRY_"`
	Storage   objectstore.Config `envPrefix:"STORAGE_"`
	Owners    OwnersConfig       `envPrefix:"OWNERS_"`
	Files     filesconfig.Config `envPrefix:"FILES_"`
}

type LogConfig struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

type AuthConfig struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
}

type OwnersConfig struct {
	Targets map[string]string `env:"GRPC_TARGETS,required,notEmpty" envSeparator:"," envKeyValSeparator:"="`
	Timeout time.Duration     `env:"TIMEOUT" envDefault:"5s"`
}

type HTTPConfig struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"60s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	MaxHeaderBytes    int           `env:"MAX_HEADER_BYTES" envDefault:"16384"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{Environment: environment, Prefix: envPrefix})
	if err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Telemetry.ServiceName == "" {
		cfg.Telemetry.ServiceName = serviceName
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	return errors.Join(
		c.HTTP.Server().Validate(),
		c.GRPC.Validate(),
		c.Auth.Validate(),
		c.Telemetry.Validate(),
		c.Storage.Validate(),
		c.Owners.Validate(),
		c.Files.Validate(),
	)
}

func (c LogConfig) Logging() logging.Config {
	return logging.Config{Level: c.Level, AddSource: c.AddSource}
}

func (c AuthConfig) Validate() error {
	if strings.TrimSpace(c.UserIDHeader) == "" {
		return errors.New("auth config: user id header is required")
	}
	return nil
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

func (c HTTPConfig) Server() httpserver.Config {
	return httpserver.Config{
		Addr:              c.Addr,
		ReadHeaderTimeout: c.ReadHeaderTimeout,
		ReadTimeout:       c.ReadTimeout,
		WriteTimeout:      c.WriteTimeout,
		IdleTimeout:       c.IdleTimeout,
		ShutdownTimeout:   c.ShutdownTimeout,
		MaxHeaderBytes:    c.MaxHeaderBytes,
	}
}
