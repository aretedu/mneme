package telemetry

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	ServiceName      string        `env:"SERVICE_NAME" envDefault:"mneme"`
	Environment      string        `env:"ENVIRONMENT" envDefault:"local"`
	TracesEndpoint   string        `env:"TRACES_ENDPOINT"`
	MetricsEndpoint  string        `env:"METRICS_ENDPOINT"`
	LogsEndpoint     string        `env:"LOGS_ENDPOINT"`
	TraceSampleRatio float64       `env:"TRACE_SAMPLE_RATIO" envDefault:"1"`
	MetricsInterval  time.Duration `env:"METRICS_INTERVAL" envDefault:"15s"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.ServiceName) == "" {
		errs = append(errs, errors.New("service name is required"))
	}
	if c.TraceSampleRatio < 0 || c.TraceSampleRatio > 1 {
		errs = append(errs, errors.New("trace sample ratio must be between 0 and 1"))
	}
	if c.MetricsInterval <= 0 {
		errs = append(errs, errors.New("metrics interval must be positive"))
	}
	for name, endpoint := range map[string]string{
		"traces":  c.TracesEndpoint,
		"metrics": c.MetricsEndpoint,
		"logs":    c.LogsEndpoint,
	} {
		if err := validEndpoint(endpoint); err != nil {
			errs = append(errs, fmt.Errorf("%s endpoint: %w", name, err))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("telemetry config: %w", err)
	}
	return nil
}

func validEndpoint(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("must be an http(s) url")
	}
	return nil
}
