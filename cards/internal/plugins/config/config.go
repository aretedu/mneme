package config

import (
	"errors"
	"strings"
)

type Config struct {
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("plugins config: database url is required")
	}

	return nil
}
