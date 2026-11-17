package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	envPrefix   = "MNEME_"
	serviceName = "mneme-assistant"
)

type Config struct {
	Log          LogConfig        `envPrefix:"LOG_"`
	HTTP         HTTPConfig       `envPrefix:"HTTP_"`
	Auth         AuthConfig       `envPrefix:"AUTH_"`
	Telemetry    telemetry.Config `envPrefix:"TELEMETRY_"`
	Cards        ClientConfig     `envPrefix:"CARDS_"`
	Editor       EditorConfig     `envPrefix:"EDITOR_"`
	PublicOrigin string           `env:"PUBLIC_ORIGIN,required,notEmpty"`
}

type LogConfig struct {
	Level     slog.Level `env:"LEVEL" envDefault:"INFO"`
	AddSource bool       `env:"ADD_SOURCE" envDefault:"false"`
}

type AuthConfig struct {
	UserIDHeader string `env:"USER_ID_HEADER" envDefault:"X-User-ID"`
	ScopeHeader  string `env:"SCOPE_HEADER" envDefault:"X-Agent-Scope"`
}

type ClientConfig struct {
	GRPCTarget string        `env:"GRPC_TARGET,required,notEmpty"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"30s"`
}

type EditorConfig struct {
	GeminiAPIKey     string        `env:"GEMINI_API_KEY"`
	GeminiModel      string        `env:"GEMINI_MODEL" envDefault:"gemini-2.5-flash"`
	GeminiEndpoint   string        `env:"GEMINI_ENDPOINT" envDefault:"https://generativelanguage.googleapis.com"`
	Timeout          time.Duration `env:"TIMEOUT" envDefault:"90s"`
	DailyLimit       int           `env:"DAILY_LIMIT" envDefault:"50"`
	PerMinute        int           `env:"PER_MINUTE" envDefault:"8"`
	MaxDocumentBytes int           `env:"MAX_DOCUMENT_BYTES" envDefault:"300000"`
	MaxOutputTokens  int           `env:"MAX_OUTPUT_TOKENS" envDefault:"32768"`
}

type HTTPConfig struct {
	Addr              string        `env:"ADDR" envDefault:":8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"15s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"120s"`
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
		c.Auth.Validate(),
		c.Telemetry.Validate(),
		c.Cards.Validate("cards"),
		c.Editor.Validate(),
		validOrigin(c.PublicOrigin),
	)
}

func validOrigin(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || (u.Path != "" && u.Path != "/") {
		return errors.New("public origin must be an http(s) origin without a path")
	}
	return nil
}

func (c LogConfig) Logging() logging.Config {
	return logging.Config{Level: c.Level, AddSource: c.AddSource}
}

func (c AuthConfig) Validate() error {
	if strings.TrimSpace(c.UserIDHeader) == "" || strings.TrimSpace(c.ScopeHeader) == "" {
		return errors.New("auth config: user id and scope headers are required")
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

func (c EditorConfig) Validate() error {
	var errs []error
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be positive"))
	}
	if c.DailyLimit <= 0 || c.PerMinute <= 0 || c.MaxDocumentBytes <= 0 || c.MaxOutputTokens <= 0 {
		errs = append(errs, errors.New("limits must be positive"))
	}
	if u, err := url.Parse(c.GeminiEndpoint); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		errs = append(errs, errors.New("gemini endpoint must be an http(s) url"))
	}
	if strings.TrimSpace(c.GeminiModel) == "" || strings.ContainsAny(c.GeminiModel, "/?#: ") {
		errs = append(errs, errors.New("gemini model is invalid"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("editor config: %w", err)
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
