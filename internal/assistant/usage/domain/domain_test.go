package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/usage/domain"
)

func TestPricesMatchExactThenLongestPrefix(t *testing.T) {
	prices, err := domain.ParsePrices("claude-haiku-5-5=0.10/0.50, gemini-2.5-flash=0.30/2.50, gemini=1/1, jev=0.042/0", "2/10")
	require.NoError(t, err)

	p, ok := prices.For("claude-haiku-5-5")
	require.True(t, ok)
	require.Equal(t, domain.Price{Input: 0.10, Output: 0.50, CacheRead: 0.01}, p)
	p, ok = prices.For("gemini-2.5-flash-001")
	require.True(t, ok)
	require.Equal(t, 0.30, p.Input)
	p, ok = prices.For("jev-1.14.0")
	require.True(t, ok)
	require.Equal(t, 0.042, p.Input)
	p, ok = prices.For("claude-opus-5-5")
	require.False(t, ok)
	require.Equal(t, domain.Price{Input: 2, Output: 10, CacheRead: 0.2}, p)
}

func TestParsePricesRejectsBadSpecs(t *testing.T) {
	for _, spec := range []string{"haiku", "haiku=1", "haiku=x/1", "haiku=-1/1", "=1/1", "a=1/1,a=2/2", "a=1/1/-1", "a=1/1/1/1"} {
		_, err := domain.ParsePrices(spec, "1/1")
		require.Error(t, err, spec)
	}

	_, err := domain.ParsePrices("", "bad")
	require.Error(t, err)
}

func TestMicrosRoundUp(t *testing.T) {
	haiku := domain.Price{Input: 0.10, Output: 0.50}
	require.Equal(t, int64(2900), haiku.Micros(domain.Spend{Input: 24000, Output: 1000}))
	require.Equal(t, int64(1), haiku.Micros(domain.Spend{Input: 3}))
	require.Equal(t, int64(0), haiku.Micros(domain.Spend{}))
	require.Equal(t, int64(0), haiku.Micros(domain.Spend{Input: -5, Output: -5}))
}

func TestCachedInputCostsLess(t *testing.T) {
	prices, err := domain.ParsePrices("sonnet=2/10/0.10,haiku=0.10/0.50", "1/1")
	require.NoError(t, err)

	sonnet, _ := prices.For("sonnet")
	require.Equal(t, int64(1000), sonnet.Micros(domain.Spend{CacheRead: 10000}))
	require.Equal(t, int64(25000), sonnet.Micros(domain.Spend{CacheWrite: 10000}))
	require.Equal(t, 30000, domain.Spend{Input: 10000, CacheRead: 10000, CacheWrite: 10000, Output: 5}.InputTotal())

	haiku, _ := prices.For("haiku")
	require.InDelta(t, 0.01, haiku.CacheRead, 1e-9)
}

func TestStatus(t *testing.T) {
	reset := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	require.Equal(t, domain.Status{Percent: 0, ResetsAt: reset}, domain.NewStatus(0, 10000, reset))
	require.Equal(t, 1, domain.NewStatus(3, 10000, reset).Percent)
	require.Equal(t, 37, domain.NewStatus(3790, 10000, reset).Percent)
	require.Equal(t, domain.Status{Percent: 99, ResetsAt: reset}, domain.NewStatus(9999, 10000, reset))
	require.Equal(t, domain.Status{Percent: 100, Exhausted: true, ResetsAt: reset}, domain.NewStatus(12000, 10000, reset))
	require.True(t, domain.NewStatus(0, 0, reset).Exhausted)
}

func TestDay(t *testing.T) {
	kyiv := time.FixedZone("EET", 2*3600)
	require.Equal(t, time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), domain.Day(time.Date(2026, 12, 7, 1, 0, 0, 0, kyiv)))
}
