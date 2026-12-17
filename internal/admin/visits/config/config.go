package config

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	Keep           time.Duration `env:"KEEP" envDefault:"2160h"`
	CleanupEvery   time.Duration `env:"CLEANUP_EVERY" envDefault:"1h"`
	CookieName     string        `env:"COOKIE_NAME" envDefault:"mneme_visitor"`
	CookieMaxAge   time.Duration `env:"COOKIE_MAX_AGE" envDefault:"8760h"`
	CookieSecure   bool          `env:"COOKIE_SECURE" envDefault:"true"`
	ClientIPHeader string        `env:"CLIENT_IP_HEADER" envDefault:"X-Client-IP"`
	CountryHeader  string        `env:"COUNTRY_HEADER" envDefault:"CF-IPCountry"`
	RateLimit      int           `env:"RATE_LIMIT" envDefault:"60"`
	RateWindow     time.Duration `env:"RATE_WINDOW" envDefault:"1m"`
}

func (c Config) Validate() error {
	var errs []error
	if c.Keep < 24*time.Hour {
		errs = append(errs, errors.New("keep must be at least 24h"))
	}

	if c.CleanupEvery <= 0 || c.RateWindow <= 0 || c.CookieMaxAge <= 0 {
		errs = append(errs, errors.New("cleanup every, rate window and cookie max age must be positive"))
	}

	if c.RateLimit < 1 {
		errs = append(errs, errors.New("rate limit must be at least 1"))
	}

	if c.CookieName == "" || c.ClientIPHeader == "" || c.CountryHeader == "" {
		errs = append(errs, errors.New("cookie name and headers must be set"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("visits config: %w", err)
	}

	return nil
}
