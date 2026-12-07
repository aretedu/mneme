package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL     string        `env:"DATABASE_URL,required,notEmpty"`
	RequestTTL      time.Duration `env:"REQUEST_TTL" envDefault:"10m"`
	CodeTTL         time.Duration `env:"CODE_TTL" envDefault:"2m"`
	AccessTTL       time.Duration `env:"ACCESS_TTL" envDefault:"1h"`
	RefreshTTL      time.Duration `env:"REFRESH_TTL" envDefault:"720h"`
	TouchEvery      time.Duration `env:"TOUCH_EVERY" envDefault:"1m"`
	StaleClientsTTL time.Duration `env:"STALE_CLIENTS_TTL" envDefault:"168h"`
	MaxPersonal     int           `env:"MAX_PERSONAL_TOKENS" envDefault:"20"`
	RateLimit       int           `env:"RATE_LIMIT" envDefault:"30"`
	RateWindow      time.Duration `env:"RATE_WINDOW" envDefault:"1m"`
	ScopeHeader     string        `env:"SCOPE_HEADER" envDefault:"X-Agent-Scope"`
	TokenHeader     string        `env:"TOKEN_HEADER" envDefault:"X-Agent-Token"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	for name, d := range map[string]time.Duration{
		"request ttl": c.RequestTTL, "code ttl": c.CodeTTL, "access ttl": c.AccessTTL, "refresh ttl": c.RefreshTTL,
		"touch every": c.TouchEvery, "stale clients ttl": c.StaleClientsTTL, "rate window": c.RateWindow,
	} {
		if d <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}

	if c.AccessTTL >= c.RefreshTTL {
		errs = append(errs, errors.New("access ttl must be shorter than refresh ttl"))
	}

	if c.MaxPersonal <= 0 || c.RateLimit <= 0 {
		errs = append(errs, errors.New("max personal tokens and rate limit must be positive"))
	}

	if strings.TrimSpace(c.ScopeHeader) == "" || strings.TrimSpace(c.TokenHeader) == "" {
		errs = append(errs, errors.New("agent headers are required"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("agents config: %w", err)
	}

	return nil
}
