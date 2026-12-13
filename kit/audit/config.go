package audit

import (
	"errors"
	"time"
)

type Config struct {
	Retention  time.Duration `env:"RETENTION" envDefault:"8760h"`
	PurgeEvery time.Duration `env:"PURGE_EVERY" envDefault:"24h"`
}

func (c Config) Validate() error {
	var errs []error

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
