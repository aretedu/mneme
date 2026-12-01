package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
)

type PlanConfig struct {
	StorageBytes int64 `env:"STORAGE_BYTES"`
	EditorDaily  int   `env:"EDITOR_DAILY"`
	ChatDaily    int   `env:"CHAT_DAILY"`
	PriceMonth   int64 `env:"PRICE_MONTH"`
	PriceYear    int64 `env:"PRICE_YEAR"`
}

type Config struct {
	DatabaseURL     string          `env:"DATABASE_URL,required,notEmpty"`
	Provider        string          `env:"PROVIDER" envDefault:"fake"`
	FakeSecret      string          `env:"FAKE_SECRET"`
	ReturnURL       string          `env:"RETURN_URL" envDefault:"http://localhost/billing"`
	Currency        string          `env:"CURRENCY" envDefault:"USD"`
	Free            PlanConfig      `envPrefix:"FREE_"`
	Plus            PlanConfig      `envPrefix:"PLUS_"`
	Pro             PlanConfig      `envPrefix:"PRO_"`
	MonthLength     time.Duration   `env:"MONTH_LENGTH" envDefault:"0s"`
	RetryDelays     []time.Duration `env:"RETRY_DELAYS" envSeparator:"," envDefault:"24h,72h,120h"`
	CheckoutTTL     time.Duration   `env:"CHECKOUT_TTL" envDefault:"30m"`
	PendingAfter    time.Duration   `env:"PENDING_AFTER" envDefault:"1h"`
	RenewalBatch    int             `env:"RENEWAL_BATCH" envDefault:"50"`
	RenewalInterval time.Duration   `env:"RENEWAL_INTERVAL" envDefault:"1m"`
}

func (c Config) Catalog() (domain.Catalog, error) {
	plan := func(id domain.PlanID, p PlanConfig) domain.Plan {
		out := domain.Plan{ID: id, Limits: domain.Limits{StorageBytes: p.StorageBytes, EditorDaily: p.EditorDaily, ChatDaily: p.ChatDaily}}
		if id != domain.Free {
			out.Prices = map[domain.Period]int64{domain.Month: p.PriceMonth, domain.Year: p.PriceYear}
		}
		return out
	}
	return domain.NewCatalog(c.Currency, []domain.Plan{plan(domain.Free, c.Free), plan(domain.Plus, c.Plus), plan(domain.Pro, c.Pro)})
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}
	switch c.Provider {
	case "fake":
		if len(c.FakeSecret) < 16 {
			errs = append(errs, errors.New("fake secret must have at least 16 characters"))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown payment provider %q", c.Provider))
	}
	if u, err := url.Parse(c.ReturnURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("return url must be an absolute http(s) url"))
	}
	if c.Free.PriceMonth != 0 || c.Free.PriceYear != 0 {
		errs = append(errs, errors.New("the free plan has no prices"))
	}
	if _, err := c.Catalog(); err != nil {
		errs = append(errs, err)
	}
	if c.MonthLength < 0 {
		errs = append(errs, errors.New("month length must not be negative"))
	}
	for _, d := range c.RetryDelays {
		if d <= 0 {
			errs = append(errs, errors.New("retry delays must be positive"))
			break
		}
	}
	if c.CheckoutTTL <= 0 || c.PendingAfter <= 0 || c.RenewalInterval <= 0 {
		errs = append(errs, errors.New("checkout ttl, pending after and renewal interval must be positive"))
	}
	if c.RenewalBatch <= 0 {
		errs = append(errs, errors.New("renewal batch must be positive"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("subscriptions config: %w", err)
	}
	return nil
}
