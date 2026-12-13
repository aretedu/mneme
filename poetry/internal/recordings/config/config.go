package config

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
	MaxBytes    int64  `env:"MAX_BYTES" envDefault:"10485760"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.MaxBytes <= 0 {
		errs = append(errs, errors.New("max bytes must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("recordings config: %w", err)
	}

	return nil
}
