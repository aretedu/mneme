package service

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const EnvPrefix = "MNEME_"

type Log struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

func (l Log) Logging() logging.Config {
	return logging.Config{Level: l.Level, AddSource: l.AddSource}
}

type HTTP struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"30s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	MaxHeaderBytes    int           `env:"MAX_HEADER_BYTES" envDefault:"16384"`
}

func (h HTTP) Server() httpserver.Config {
	return httpserver.Config{
		Addr:              h.Addr,
		ReadHeaderTimeout: h.ReadHeaderTimeout,
		ReadTimeout:       h.ReadTimeout,
		WriteTimeout:      h.WriteTimeout,
		IdleTimeout:       h.IdleTimeout,
		ShutdownTimeout:   h.ShutdownTimeout,
		MaxHeaderBytes:    h.MaxHeaderBytes,
	}
}

type Auth struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
	RoleHeader   string `env:"ROLE_HEADER" envDefault:"X-User-Role"`
}

func (a Auth) Validate() error {
	if strings.TrimSpace(a.UserIDHeader) == "" {
		return errors.New("auth config: user id header is required")
	}

	if strings.TrimSpace(a.RoleHeader) == "" {
		return errors.New("auth config: role header is required")
	}

	return nil
}

type Client struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"10s"`
}

func (c Client) Validate(name string) error {
	var errs []error
	if strings.TrimSpace(c.GRPCTarget) == "" {
		errs = append(errs, errors.New("grpc target is required"))
	}

	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("%s config: %w", name, err)
	}

	return nil
}

type Base struct {
	Log       Log              `envPrefix:"LOG_"`
	HTTP      HTTP             `envPrefix:"HTTP_"`
	Auth      Auth             `envPrefix:"AUTH_"`
	Telemetry telemetry.Config `envPrefix:"TELEMETRY_"`
}

func (b *Base) Common() *Base {
	return b
}

func (b Base) Validate() error {
	return errors.Join(b.HTTP.Server().Validate(), b.Auth.Validate(), b.Telemetry.Validate())
}

type Config interface {
	Common() *Base
	Validate() error
}

func Load[C any, P interface {
	*C
	Config
}](name string, environment, defaults map[string]string) (C, error) {
	if environment == nil {
		environment = env.ToMap(os.Environ())
	}

	merged := make(map[string]string, len(environment)+len(defaults))
	for k, v := range defaults {
		merged[k] = v
	}

	for k, v := range environment {
		merged[k] = v
	}

	cfg, err := env.ParseAsWithOptions[C](env.Options{Environment: merged, Prefix: EnvPrefix})
	if err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}

	base := P(&cfg).Common()
	if base.Telemetry.ServiceName == "" {
		base.Telemetry.ServiceName = name
	}

	if err := P(&cfg).Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}
