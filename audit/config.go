package audit

import (
	"errors"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL string        `env:"DATABASE_URL,required,notEmpty"`
	Retention   time.Duration `env:"RETENTION" envDefault:"8760h"`
	PurgeEvery  time.Duration `env:"PURGE_EVERY" envDefault:"24h"`
}

func (c Config) Validate() error {
	var errs []error

	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if c.Retention < 0 {
		errs = append(errs, errors.New("retention must not be negative"))
	}

	if c.PurgeEvery <= 0 {
		errs = append(errs, errors.New("purge interval must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return errors.Join(errors.New("audit config"), err)
	}

	return nil
}
