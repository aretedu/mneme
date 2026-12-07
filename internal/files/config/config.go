package config

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	DatabaseURL       string `env:"DATABASE_URL,required,notEmpty"`
	DefaultQuotaBytes int64  `env:"DEFAULT_QUOTA_BYTES" envDefault:"134217728"`
	MaxFileBytes      int64  `env:"MAX_FILE_BYTES" envDefault:"26214400"`
	MaxPageSize       int    `env:"MAX_PAGE_SIZE" envDefault:"100"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.DefaultQuotaBytes < 0 {
		errs = append(errs, errors.New("default quota must not be negative"))
	}

	if c.MaxFileBytes <= 0 {
		errs = append(errs, errors.New("max file bytes must be positive"))
	}

	if c.MaxPageSize <= 0 {
		errs = append(errs, errors.New("max page size must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("files config: %w", err)
	}

	return nil
}
