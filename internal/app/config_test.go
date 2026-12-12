package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
)

func base() map[string]string {
	return map[string]string{
		"MNEME_SUBSCRIPTIONS_DATABASE_URL": "postgres://billing:billing@localhost:5432/billing",
		"MNEME_SUBSCRIPTIONS_FAKE_SECRET":  "local-fake-secret-123",
		"MNEME_AUDIT_DATABASE_URL":         "postgres://billing:billing@localhost:5432/billing",
	}
}

func TestDefaults(t *testing.T) {
	cfg, err := LoadConfig(base())
	require.NoError(t, err)
	s := cfg.Subscriptions
	assert.Equal(t, "fake", s.Provider)
	assert.Equal(t, []time.Duration{24 * time.Hour, 72 * time.Hour, 120 * time.Hour}, s.RetryDelays)
	cat, err := s.Catalog()
	require.NoError(t, err)
	plus, _ := cat.Plan(domain.Plus)
	pro, _ := cat.Plan(domain.Pro)
	free, _ := cat.Plan(domain.Free)
	assert.EqualValues(t, 128<<20, free.Limits.StorageBytes)
	assert.EqualValues(t, 2<<30, plus.Limits.StorageBytes)
	assert.EqualValues(t, 10<<30, pro.Limits.StorageBytes)
	assert.EqualValues(t, 100, plus.Prices[domain.Month])
	assert.EqualValues(t, 5000, pro.Prices[domain.Year])
}

func TestInvalid(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"short secret":     {"MNEME_SUBSCRIPTIONS_FAKE_SECRET": "x"},
		"unknown provider": {"MNEME_SUBSCRIPTIONS_PROVIDER": "paypal"},
		"cheaper pro":      {"MNEME_SUBSCRIPTIONS_PRO_PRICE_MONTH": "50"},
		"relative return":  {"MNEME_SUBSCRIPTIONS_RETURN_URL": "/billing"},
		"free with price":  {"MNEME_SUBSCRIPTIONS_FREE_PRICE_MONTH": "1"},
	} {
		t.Run(name, func(t *testing.T) {
			e := base()
			for k, v := range env {
				e[k] = v
			}

			_, err := LoadConfig(e)
			require.Error(t, err)
		})
	}
}
