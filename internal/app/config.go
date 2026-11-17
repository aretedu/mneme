package app

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
	accountsconfig "github.com/aretedu/mneme-users/internal/accounts/config"
	agentsconfig "github.com/aretedu/mneme-users/internal/agents/config"
	identityconfig "github.com/aretedu/mneme-users/internal/identity/config"
)

const (
	envPrefix   = "MNEME_"
	serviceName = "mneme-users"
)

type Config struct {
	Log       LogConfig             `envPrefix:"LOG_"`
	HTTP      HTTPConfig            `envPrefix:"HTTP_"`
	GRPC      grpcx.ServerConfig    `envPrefix:"GRPC_"`
	Auth      AuthConfig            `envPrefix:"AUTH_"`
	Telemetry telemetry.Config      `envPrefix:"TELEMETRY_"`
	Cards     CardsConfig           `envPrefix:"CARDS_"`
	Drive     DriveConfig           `envPrefix:"DRIVE_"`
	Audio     DriveConfig           `envPrefix:"AUDIO_"`
	Accounts  accountsconfig.Config `envPrefix:"ACCOUNTS_"`
	Identity  identityconfig.Config `envPrefix:"IDENTITY_"`
	Agents    agentsconfig.Config   `envPrefix:"AGENTS_"`
}

type LogConfig struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

type AuthConfig struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
}

type CardsConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"10s"`
}

type DriveConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"10s"`
}

func (c DriveConfig) Validate() error {
	var errs []error
	if strings.TrimSpace(c.GRPCTarget) == "" {
		errs = append(errs, errors.New("grpc target is required"))
	}
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("client config: %w", err)
	}
	return nil
}

type HTTPConfig struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"30s"`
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
		c.Cards.Validate(),
		c.Drive.Validate(),
		c.Audio.Validate(),
		c.Accounts.Validate(),
		c.Identity.Validate(),
		c.Agents.Validate(),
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

func (c CardsConfig) Validate() error {
	var errs []error
	if strings.TrimSpace(c.GRPCTarget) == "" {
		errs = append(errs, errors.New("grpc target is required"))
	}
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("cards config: %w", err)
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
