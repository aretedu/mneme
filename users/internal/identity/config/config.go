package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL        string        `env:"DATABASE_URL,required,notEmpty"`
	PublicOrigin       string        `env:"PUBLIC_ORIGIN,required,notEmpty"`
	GoogleIssuer       string        `env:"GOOGLE_ISSUER" envDefault:"https://accounts.google.com"`
	GoogleClientID     string        `env:"GOOGLE_CLIENT_ID,required,notEmpty"`
	GoogleClientSecret string        `env:"GOOGLE_CLIENT_SECRET,required,notEmpty"`
	SessionTTL         time.Duration `env:"SESSION_TTL" envDefault:"720h"`
	SessionRenewAfter  time.Duration `env:"SESSION_RENEW_AFTER" envDefault:"1h"`
	LoginTTL           time.Duration `env:"LOGIN_TTL" envDefault:"10m"`
	CookieName         string        `env:"COOKIE_NAME" envDefault:"mneme_session"`
	CookieSecure       bool          `env:"COOKIE_SECURE" envDefault:"true"`
}

func (c Config) RedirectURL() string {
	return strings.TrimRight(c.PublicOrigin, "/") + "/auth/google/callback"
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if err := origin(c.PublicOrigin); err != nil {
		errs = append(errs, fmt.Errorf("public origin %w", err))
	}

	if u, err := url.Parse(c.GoogleIssuer); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		errs = append(errs, errors.New("google issuer must be an http(s) url"))
	}

	if strings.TrimSpace(c.GoogleClientID) == "" {
		errs = append(errs, errors.New("google client id is required"))
	}

	if strings.TrimSpace(c.GoogleClientSecret) == "" {
		errs = append(errs, errors.New("google client secret is required"))
	}

	for name, d := range map[string]time.Duration{
		"session ttl": c.SessionTTL, "session renew after": c.SessionRenewAfter, "login ttl": c.LoginTTL,
	} {
		if d <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}

	if c.SessionRenewAfter >= c.SessionTTL {
		errs = append(errs, errors.New("session renew after must be shorter than session ttl"))
	}

	if strings.TrimSpace(c.CookieName) == "" || strings.ContainsAny(c.CookieName, " ;=,") {
		errs = append(errs, errors.New("cookie name is invalid"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("identity config: %w", err)
	}

	return nil
}

func origin(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("must be an http(s) origin")
	}

	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return errors.New("must not contain a path, query or credentials")
	}

	return nil
}
