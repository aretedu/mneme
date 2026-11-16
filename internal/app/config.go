package app

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	lessonsconfig "github.com/aretedu/mneme-audio/internal/lessons/config"
	speechconfig "github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	envPrefix   = "MNEME_"
	serviceName = "mneme-audio"
)

type Config struct {
	Log       LogConfig            `envPrefix:"LOG_"`
	HTTP      HTTPConfig           `envPrefix:"HTTP_"`
	GRPC      grpcx.ServerConfig   `envPrefix:"GRPC_"`
	Auth      AuthConfig           `envPrefix:"AUTH_"`
	Telemetry telemetry.Config     `envPrefix:"TELEMETRY_"`
	Drive     ClientConfig         `envPrefix:"DRIVE_"`
	Cards     ClientConfig         `envPrefix:"CARDS_"`
	Speech    speechconfig.Config  `envPrefix:"SPEECH_"`
	Lessons   lessonsconfig.Config `envPrefix:"LESSONS_"`
}

type LogConfig struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

type AuthConfig struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
}

type ClientConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"30s"`
}

type HTTPConfig struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"60s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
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
		c.Drive.Validate("drive"),
		c.Cards.Validate("cards"),
		c.Speech.Validate(),
		c.Lessons.Validate(),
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

func (c ClientConfig) Validate(name string) error {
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
