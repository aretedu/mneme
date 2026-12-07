package grpcx

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type ServerConfig struct {
	Addr            string        `env:"ADDR" envDefault:":9090"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func (c ServerConfig) Validate() error {
	var errs []error
	if strings.TrimSpace(c.Addr) == "" {
		errs = append(errs, errors.New("addr is required"))
	}

	if c.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("shutdown timeout must be positive"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("grpc config: %w", err)
	}

	return nil
}
