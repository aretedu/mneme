package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"uuid"
)

type Price struct {
	Input     float64
	Output    float64
	CacheRead float64
}

const (
	cacheReadDivisor = 10
	cacheWriteShare  = 1.25
)

type Spend struct {
	Input      int
	CacheRead  int
	CacheWrite int
	Output     int
}

func (s Spend) InputTotal() int {
	return max(s.Input, 0) + max(s.CacheRead, 0) + max(s.CacheWrite, 0)
}

func (p Price) Micros(s Spend) int64 {
	cost := float64(max(s.Input, 0))*p.Input + float64(max(s.CacheRead, 0))*p.CacheRead +
		float64(max(s.CacheWrite, 0))*p.Input*cacheWriteShare + float64(max(s.Output, 0))*p.Output

	return int64(math.Ceil(cost))
}

type Prices struct {
	models   map[string]Price
	prefixes []string
	fallback Price
}

func ParsePrices(spec, fallback string) (Prices, error) {
	fb, err := parsePrice(fallback)
	if err != nil {
		return Prices{}, fmt.Errorf("fallback price: %w", err)
	}

	out := Prices{models: map[string]Price{}, fallback: fb}

	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		name, value, ok := strings.Cut(item, "=")

		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return Prices{}, fmt.Errorf("price %q must look like model=input/output", item)
		}

		price, err := parsePrice(value)
		if err != nil {
			return Prices{}, fmt.Errorf("price of %q: %w", name, err)
		}

		if _, dup := out.models[name]; dup {
			return Prices{}, fmt.Errorf("model %q is priced twice", name)
		}

		out.models[name] = price
		out.prefixes = append(out.prefixes, name)
	}

	sort.Slice(out.prefixes, func(i, j int) bool { return len(out.prefixes[i]) > len(out.prefixes[j]) })

	return out, nil
}

func parsePrice(s string) (Price, error) {
	parts := strings.Split(strings.TrimSpace(s), "/")
	if len(parts) != 2 && len(parts) != 3 {
		return Price{}, errors.New("must be input/output or input/output/cache-read dollars per million tokens")
	}

	in, out := parts[0], parts[1]

	input, err := strconv.ParseFloat(strings.TrimSpace(in), 64)
	if err != nil || input < 0 || math.IsInf(input, 0) {
		return Price{}, errors.New("input price must be a non-negative number")
	}

	output, err := strconv.ParseFloat(strings.TrimSpace(out), 64)
	if err != nil || output < 0 || math.IsInf(output, 0) {
		return Price{}, errors.New("output price must be a non-negative number")
	}

	cached := input / cacheReadDivisor
	if len(parts) == 3 {
		cached, err = strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		if err != nil || cached < 0 || math.IsInf(cached, 0) {
			return Price{}, errors.New("cache read price must be a non-negative number")
		}
	}

	return Price{Input: input, Output: output, CacheRead: cached}, nil
}

func (p Prices) For(model string) (Price, bool) {
	if price, ok := p.models[model]; ok {
		return price, true
	}

	for _, prefix := range p.prefixes {
		if strings.HasPrefix(model, prefix) {
			return p.models[prefix], true
		}
	}

	return p.fallback, false
}

type Status struct {
	Percent   int
	Exhausted bool
	ResetsAt  time.Time
}

func NewStatus(spent, budget int64, resetsAt time.Time) Status {
	if budget <= 0 || spent >= budget {
		return Status{Percent: 100, Exhausted: true, ResetsAt: resetsAt}
	}

	percent := int(spent * 100 / budget)
	if spent > 0 {
		percent = max(percent, 1)
	}

	return Status{Percent: min(percent, 99), ResetsAt: resetsAt}
}

func Day(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

type Call struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	At           time.Time
	Model        string
	Feature      string
	InputTokens  int
	OutputTokens int
	Micros       int64
}

type DayUsage struct {
	Day    time.Time
	Micros int64
}

type Tokens struct {
	Input  int64
	Output int64
}
