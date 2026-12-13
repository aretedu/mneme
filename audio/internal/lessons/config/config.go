package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL  string        `env:"DATABASE_URL,required,notEmpty"`
	Workers      int           `env:"WORKERS" envDefault:"1"`
	PollInterval time.Duration `env:"POLL_INTERVAL" envDefault:"2s"`
	MaxCards     int           `env:"MAX_CARDS" envDefault:"300"`
	MaxDuration  time.Duration `env:"MAX_DURATION" envDefault:"60m"`
	MaxActive    int           `env:"MAX_ACTIVE" envDefault:"3"`
	MaxBodyBytes int64         `env:"MAX_BODY_BYTES" envDefault:"16384"`
	CacheSamples int           `env:"CACHE_SAMPLES" envDefault:"4000000"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.Workers <= 0 || c.MaxCards <= 0 || c.MaxActive <= 0 || c.MaxBodyBytes <= 0 || c.CacheSamples < 0 {
		errs = append(errs, errors.New("workers, max cards, max active and max body bytes must be positive"))
	}

	if c.PollInterval <= 0 || c.MaxDuration <= 0 {
		errs = append(errs, errors.New("poll interval and max duration must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("lessons config: %w", err)
	}

	return nil
}
