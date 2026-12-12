package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL  string        `env:"DATABASE_URL,required,notEmpty"`
	KeepViews    time.Duration `env:"KEEP_VIEWS" envDefault:"8760h"`
	CleanupEvery time.Duration `env:"CLEANUP_EVERY" envDefault:"24h"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.KeepViews < 24*time.Hour {
		errs = append(errs, errors.New("keep views must be at least 24h"))
	}

	if c.CleanupEvery <= 0 {
		errs = append(errs, errors.New("cleanup every must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("journal config: %w", err)
	}

	return nil
}
