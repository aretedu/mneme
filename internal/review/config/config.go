package config

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	MaxBodyBytes   int64  `env:"MAX_BODY_BYTES" envDefault:"65536"`
	DatabaseURL    string `env:"DATABASE_URL,required,notEmpty"`
	NewCardsPerDay int    `env:"NEW_CARDS_PER_DAY" envDefault:"20"`
}

func (c Config) Validate() error {
	var errs []error
	if c.MaxBodyBytes <= 0 {
		errs = append(errs, errors.New("max body bytes must be positive"))
	}
	if c.NewCardsPerDay < 0 {
		errs = append(errs, errors.New("new cards per day must not be negative"))
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("review config: %w", err)
	}
	return nil
}
