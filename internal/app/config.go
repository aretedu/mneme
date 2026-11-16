package app

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	cardsconfig "github.com/aretedu/mneme-cards/internal/cards/config"
	decksconfig "github.com/aretedu/mneme-cards/internal/decks/config"
	pluginsconfig "github.com/aretedu/mneme-cards/internal/plugins/config"
	reviewconfig "github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	envPrefix   = "MNEME_"
	serviceName = "mneme-cards"
)

type Config struct {
	Log       LogConfig            `envPrefix:"LOG_"`
	HTTP      HTTPConfig           `envPrefix:"HTTP_"`
	GRPC      grpcx.ServerConfig   `envPrefix:"GRPC_"`
	Auth      AuthConfig           `envPrefix:"AUTH_"`
	Telemetry telemetry.Config     `envPrefix:"TELEMETRY_"`
	Drive     DriveConfig          `envPrefix:"DRIVE_"`
	Users     UsersConfig          `envPrefix:"USERS_"`
	Cards     cardsconfig.Config   `envPrefix:"CARDS_"`
	Decks     decksconfig.Config   `envPrefix:"DECKS_"`
	Plugins   pluginsconfig.Config `envPrefix:"PLUGINS_"`
	Review    reviewconfig.Config  `envPrefix:"REVIEW_"`
}

type LogConfig struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

type UsersConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"2s"`
}

func (c UsersConfig) Validate() error {
	var errs []error
	if strings.TrimSpace(c.GRPCTarget) == "" {
		errs = append(errs, errors.New("grpc target is required"))
	}
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("users config: %w", err)
	}
	return nil
}

type DriveConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"30s"`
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
		return fmt.Errorf("drive config: %w", err)
	}
	return nil
}

type AuthConfig struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
}

type HTTPConfig struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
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
		c.Drive.Validate(),
		c.Users.Validate(),
		c.Cards.Validate(),
		c.Decks.Validate(),
		c.Plugins.Validate(),
		c.Review.Validate(),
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
