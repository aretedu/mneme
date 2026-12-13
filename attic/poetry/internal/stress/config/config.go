package config

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	DatabaseURL    string `env:"DATABASE_URL,required,notEmpty"`
	DictionaryPath string `env:"DICTIONARY_PATH"`
	MaxBodyBytes   int64  `env:"MAX_BODY_BYTES" envDefault:"262144"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.MaxBodyBytes <= 0 {
		errs = append(errs, errors.New("max body bytes must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("stress config: %w", err)
	}

	return nil
}
