package config

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	KeepViews    time.Duration `env:"KEEP_VIEWS" envDefault:"8760h"`
	CleanupEvery time.Duration `env:"CLEANUP_EVERY" envDefault:"24h"`
}

func (c Config) Validate() error {
	var errs []error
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
