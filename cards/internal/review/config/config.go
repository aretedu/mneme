package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/aretedu/mneme-cards/internal/review/domain"
)

type Config struct {
	MaxBodyBytes   int64   `env:"MAX_BODY_BYTES" envDefault:"65536"`
	DatabaseURL    string  `env:"DATABASE_URL,required,notEmpty"`
	NewCardsPerDay int     `env:"NEW_CARDS_PER_DAY" envDefault:"20"`
	Algorithm      string  `env:"ALGORITHM" envDefault:"fsrs"`
	RetireAfter    int     `env:"RETIRE_AFTER" envDefault:"0"`
	Retention      float64 `env:"RETENTION" envDefault:"0.9"`
}

func (c Config) Defaults() domain.Settings {
	retention := c.Retention
	if retention == 0 {
		retention = domain.DefaultRetention
	}

	return domain.Settings{Algorithm: domain.AlgorithmAuto, RetireAfter: c.RetireAfter, Retention: retention}
}

func (c Config) DefaultAlgorithm() domain.Algorithm {
	if c.Algorithm == "" {
		return domain.AlgorithmFSRS
	}

	return domain.Algorithm(c.Algorithm)
}

func (c Config) Validate() error {
	var errs []error
	if c.MaxBodyBytes <= 0 {
		errs = append(errs, errors.New("max body bytes must be positive"))
	}

	if c.NewCardsPerDay < 0 {
		errs = append(errs, errors.New("new cards per day must not be negative"))
	}

	if a, err := domain.ParseAlgorithm(string(c.DefaultAlgorithm())); err != nil || a == domain.AlgorithmAuto {
		errs = append(errs, errors.New("algorithm must be one of sm2, fsrs, leitner"))
	}

	if err := c.Defaults().Validate(); err != nil {
		errs = append(errs, err)
	}

	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("review config: %w", err)
	}

	return nil
}
