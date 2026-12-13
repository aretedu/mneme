package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aretedu/mneme-assistant/internal/usage/domain"
)

type Config struct {
	DatabaseURL  string        `env:"DATABASE_URL,required,notEmpty"`
	Prices       string        `env:"PRICES" envDefault:"claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10,jev=0.042/0"`
	UnknownPrice string        `env:"UNKNOWN_PRICE" envDefault:"2/10"`
	DailyMicros  int64         `env:"DAILY_MICROS" envDefault:"10000"`
	Keep         time.Duration `env:"KEEP" envDefault:"840h"`
	KeepCalls    time.Duration `env:"KEEP_CALLS" envDefault:"2160h"`
	CleanupEvery time.Duration `env:"CLEANUP_EVERY" envDefault:"1h"`
}

func (c Config) PriceList() (domain.Prices, error) {
	return domain.ParsePrices(c.Prices, c.UnknownPrice)
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if _, err := c.PriceList(); err != nil {
		errs = append(errs, err)
	}

	if c.DailyMicros <= 0 {
		errs = append(errs, errors.New("daily micros must be positive"))
	}

	if c.Keep < 48*time.Hour {
		errs = append(errs, errors.New("keep must be at least 48h"))
	}

	if c.KeepCalls < 24*time.Hour {
		errs = append(errs, errors.New("keep calls must be at least 24h"))
	}

	if c.CleanupEvery <= 0 {
		errs = append(errs, errors.New("cleanup every must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("usage config: %w", err)
	}

	return nil
}
