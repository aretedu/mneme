package config

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	MaxBodyBytes  int64  `env:"MAX_BODY_BYTES" envDefault:"65536"`
	MaxImageBytes int64  `env:"MAX_IMAGE_BYTES" envDefault:"10485760"`
	DatabaseURL   string `env:"DATABASE_URL,required,notEmpty"`
}

func (c Config) Validate() error {
	var errs []error
	if c.MaxBodyBytes <= 0 {
		errs = append(errs, errors.New("max body bytes must be positive"))
	}

	if c.MaxImageBytes <= 0 {
		errs = append(errs, errors.New("max image bytes must be positive"))
	}

	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("cards config: %w", err)
	}

	return nil
}
