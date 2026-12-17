package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/aretedu/mneme/internal/assistant/usage/domain"
)

type Config struct {
	Prices       string        `env:"PRICES"`
	UnknownPrice string        `env:"UNKNOWN_PRICE" envDefault:"2/10"`
	DailyMicros  int64         `env:"DAILY_MICROS" envDefault:"200000"`
	TotalMicros  int64         `env:"TOTAL_DAILY_MICROS" envDefault:"5000000"`
	Keep         time.Duration `env:"KEEP" envDefault:"840h"`
	KeepCalls    time.Duration `env:"KEEP_CALLS" envDefault:"2160h"`
	CleanupEvery time.Duration `env:"CLEANUP_EVERY" envDefault:"1h"`
}

const DefaultPrices = "claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10/0.10,claude-opus-5-5=4/20/0.20," +
	"jev=0.042/0"

func (c Config) PriceList() (domain.Prices, error) {
	spec := c.Prices
	if spec == "" {
		spec = DefaultPrices
	}

	return domain.ParsePrices(spec, c.UnknownPrice)
}

func (c Config) Validate() error {
	var errs []error
	if _, err := c.PriceList(); err != nil {
		errs = append(errs, err)
	}

	if c.DailyMicros <= 0 {
		errs = append(errs, errors.New("daily micros must be positive"))
	}

	if c.TotalMicros < c.DailyMicros {
		errs = append(errs, errors.New("total daily micros must not be below daily micros"))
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
