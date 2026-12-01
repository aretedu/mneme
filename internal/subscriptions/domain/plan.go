package domain

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

type PlanID string

const (
	Free PlanID = "free"
	Plus PlanID = "plus"
	Pro  PlanID = "pro"
)

type Period string

const (
	Month Period = "month"
	Year  Period = "year"
)

var (
	Periods        = []Period{Month, Year}
	currencyFormat = regexp.MustCompile(`^[A-Z]{3}$`)
)

func ParsePlan(s string) (PlanID, error) {
	switch PlanID(s) {
	case Free, Plus, Pro:
		return PlanID(s), nil
	}
	return "", fmt.Errorf("%w: unknown plan %q", ErrInvalid, s)
}

func ParsePeriod(s string) (Period, error) {
	switch Period(s) {
	case Month, Year:
		return Period(s), nil
	}
	return "", fmt.Errorf("%w: unknown period %q", ErrInvalid, s)
}

func (p Period) rank() int {
	if p == Year {
		return 1
	}
	return 0
}

type Money struct {
	Amount   int64
	Currency string
}

type Limits struct {
	StorageBytes int64
	EditorDaily  int
	ChatDaily    int
}

type Plan struct {
	ID     PlanID
	Limits Limits
	Prices map[Period]int64
}

func (p Plan) Paid() bool {
	return p.ID != Free
}

type Catalog struct {
	currency string
	plans    []Plan
}

func NewCatalog(currency string, plans []Plan) (Catalog, error) {
	var errs []error
	if !currencyFormat.MatchString(currency) {
		errs = append(errs, fmt.Errorf("currency %q must be an ISO 4217 code", currency))
	}
	order := []PlanID{Free, Plus, Pro}
	if len(plans) != len(order) {
		return Catalog{}, fmt.Errorf("catalog needs exactly the plans %v", order)
	}
	for i, plan := range plans {
		if plan.ID != order[i] {
			errs = append(errs, fmt.Errorf("plan %d must be %q, got %q", i, order[i], plan.ID))
		}
		if plan.Limits.StorageBytes <= 0 || plan.Limits.EditorDaily < 0 || plan.Limits.ChatDaily < 0 {
			errs = append(errs, fmt.Errorf("plan %q has invalid limits", plan.ID))
		}
		if !plan.Paid() {
			if len(plan.Prices) != 0 {
				errs = append(errs, errors.New("the free plan has no prices"))
			}
			continue
		}
		month, year := plan.Prices[Month], plan.Prices[Year]
		if month <= 0 || year <= month {
			errs = append(errs, fmt.Errorf("plan %q needs a positive monthly price and a higher yearly price", plan.ID))
		}
		if i > 1 {
			prev := plans[i-1]
			if month <= prev.Prices[Month] || year <= prev.Prices[Year] {
				errs = append(errs, fmt.Errorf("plan %q must cost more than %q in every period", plan.ID, prev.ID))
			}
		}
		if i > 0 {
			prev := plans[i-1]
			if plan.Limits.StorageBytes < prev.Limits.StorageBytes || plan.Limits.EditorDaily < prev.Limits.EditorDaily || plan.Limits.ChatDaily < prev.Limits.ChatDaily {
				errs = append(errs, fmt.Errorf("plan %q must not give less than %q", plan.ID, prev.ID))
			}
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Catalog{}, err
	}
	return Catalog{currency: currency, plans: plans}, nil
}

func (c Catalog) Currency() string {
	return c.currency
}

func (c Catalog) Plans() []Plan {
	return c.plans
}

func (c Catalog) Plan(id PlanID) (Plan, bool) {
	for _, p := range c.plans {
		if p.ID == id {
			return p, true
		}
	}
	return Plan{}, false
}

func (c Catalog) rank(id PlanID) int {
	for i, p := range c.plans {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (c Catalog) Price(id PlanID, period Period) (Money, error) {
	plan, ok := c.Plan(id)
	if !ok || !plan.Paid() {
		return Money{}, fmt.Errorf("%w: plan %q has no price", ErrInvalid, id)
	}
	amount, ok := plan.Prices[period]
	if !ok {
		return Money{}, fmt.Errorf("%w: plan %q has no %s price", ErrInvalid, id, period)
	}
	return Money{Amount: amount, Currency: c.currency}, nil
}

func (c Catalog) IsUpgrade(fromPlan PlanID, fromPeriod Period, toPlan PlanID, toPeriod Period) bool {
	from, to := c.rank(fromPlan), c.rank(toPlan)
	if to > from {
		return toPeriod.rank() >= fromPeriod.rank()
	}
	return to == from && toPeriod.rank() > fromPeriod.rank()
}

type Calendar struct {
	Month time.Duration
}

func (c Calendar) Advance(t time.Time, period Period) time.Time {
	if c.Month > 0 {
		if period == Year {
			return t.Add(12 * c.Month)
		}
		return t.Add(c.Month)
	}
	if period == Year {
		return t.AddDate(1, 0, 0)
	}
	return t.AddDate(0, 1, 0)
}
