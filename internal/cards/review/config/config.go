package config

import (
	"errors"
	"fmt"

	"github.com/aretedu/mneme/internal/cards/review/domain"
)

type Config struct {
	MaxBodyBytes   int64   `env:"MAX_BODY_BYTES" envDefault:"65536"`
	NewCardsPerDay int     `env:"NEW_CARDS_PER_DAY" envDefault:"20"`
	Algorithm      string  `env:"ALGORITHM" envDefault:"fsrs"`
	RetireAfter    int     `env:"RETIRE_AFTER" envDefault:"0"`
	Retention      float64 `env:"RETENTION" envDefault:"0.9"`
	RecallsPerDay  int     `env:"RECALLS_PER_DAY" envDefault:"5"`
	RecallAfter    int     `env:"RECALL_AFTER_DAYS" envDefault:"30"`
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

	if c.RecallsPerDay < 0 {
		errs = append(errs, errors.New("recalls per day must not be negative"))
	}

	if c.RecallAfter < 0 {
		errs = append(errs, errors.New("recall after days must not be negative"))
	}

	if a, err := domain.ParseAlgorithm(string(c.DefaultAlgorithm())); err != nil || a == domain.AlgorithmAuto {
		errs = append(errs, errors.New("algorithm must be one of sm2, fsrs, leitner"))
	}

	if err := c.Defaults().Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("review config: %w", err)
	}

	return nil
}
