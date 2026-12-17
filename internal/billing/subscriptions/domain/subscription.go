package domain

import (
	"errors"
	"time"
	"uuid"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalid        = errors.New("invalid request")
	ErrSamePlan       = errors.New("you already have this plan")
	ErrScheduleOnly   = errors.New("this change starts with the next period; schedule it instead of paying now")
	ErrNeedsCheckout  = errors.New("this change is an upgrade; pay for it instead of scheduling it")
	ErrNoSubscription = errors.New("you have no paid subscription")
	ErrNotCancelled   = errors.New("the subscription is not cancelled")
	ErrSalesClosed    = errors.New("paid plans are not on sale yet")
)

type Status string

const (
	Active  Status = "active"
	PastDue Status = "past_due"
	Ended   Status = "ended"
)

type Subscription struct {
	UserID            uuid.UUID
	Plan              PlanID
	Period            Period
	Status            Status
	PeriodStart       time.Time
	PeriodEnd         time.Time
	CancelAtPeriodEnd bool
	NextPlan          PlanID
	NextPeriod        Period
	Retries           int
	NextAttemptAt     time.Time
	RenewingPaymentID *uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (s *Subscription) Current() bool {
	return s != nil && s.Status != Ended
}

func EffectivePlan(s *Subscription) PlanID {
	if s.Current() {
		return s.Plan
	}

	return Free
}

type Quote struct {
	Price  Money
	Credit int64
	Amount Money
}

func NewQuote(c Catalog, s *Subscription, plan PlanID, period Period, now time.Time) (Quote, error) {
	if plan == Free {
		return Quote{}, ErrScheduleOnly
	}

	price, err := c.Price(plan, period)
	if err != nil {
		return Quote{}, err
	}

	full := Quote{Price: price, Amount: price}
	if !s.Current() || s.Status == PastDue {
		return full, nil
	}

	if s.Plan == plan && s.Period == period {
		return Quote{}, ErrSamePlan
	}

	if !c.IsUpgrade(s.Plan, s.Period, plan, period) {
		return Quote{}, ErrScheduleOnly
	}

	current, err := c.Price(s.Plan, s.Period)
	if err != nil {
		return Quote{}, err
	}

	credit := unused(current.Amount, s.PeriodStart, s.PeriodEnd, now)

	return Quote{
		Price: price, Credit: credit, Amount: Money{Amount: price.Amount - credit, Currency: price.Currency},
	}, nil
}

func unused(amount int64, start, end, now time.Time) int64 {
	total := end.Sub(start)

	left := end.Sub(now)
	if total <= 0 || left <= 0 {
		return 0
	}

	if left >= total {
		return amount
	}

	return int64(float64(amount) * float64(left) / float64(total))
}

func Activate(
	prev *Subscription, userID uuid.UUID, plan PlanID, period Period, cal Calendar, now time.Time,
) Subscription {
	created := now
	if prev != nil {
		created = prev.CreatedAt
	}

	end := cal.Advance(now, period)

	return Subscription{
		UserID:        userID,
		Plan:          plan,
		Period:        period,
		Status:        Active,
		PeriodStart:   now,
		PeriodEnd:     end,
		NextAttemptAt: end,
		CreatedAt:     created,
		UpdatedAt:     now,
	}
}

func (s *Subscription) Cancel(now time.Time) error {
	if !s.Current() {
		return ErrNoSubscription
	}

	if s.Status == PastDue {
		s.End(now)
		return nil
	}

	s.CancelAtPeriodEnd = true
	s.NextPlan, s.NextPeriod = "", ""
	s.UpdatedAt = now

	return nil
}

func (s *Subscription) Resume(now time.Time) error {
	if !s.Current() {
		return ErrNoSubscription
	}

	if !s.CancelAtPeriodEnd {
		return ErrNotCancelled
	}

	s.CancelAtPeriodEnd = false
	s.UpdatedAt = now

	return nil
}

func (s *Subscription) Schedule(c Catalog, plan PlanID, period Period, now time.Time) error {
	if !s.Current() || s.Status != Active {
		return ErrNoSubscription
	}

	if plan == Free {
		return s.Cancel(now)
	}

	if _, err := c.Price(plan, period); err != nil {
		return err
	}

	if plan == s.Plan && period == s.Period {
		s.NextPlan, s.NextPeriod = "", ""
		s.CancelAtPeriodEnd = false
		s.UpdatedAt = now

		return nil
	}

	if c.IsUpgrade(s.Plan, s.Period, plan, period) {
		return ErrNeedsCheckout
	}

	s.NextPlan, s.NextPeriod = plan, period
	s.CancelAtPeriodEnd = false
	s.UpdatedAt = now

	return nil
}

func (s *Subscription) BeginRenewal(now time.Time) bool {
	if s.CancelAtPeriodEnd {
		s.End(now)
		return false
	}

	if s.NextPlan != "" {
		s.Plan, s.Period = s.NextPlan, s.NextPeriod
		s.NextPlan, s.NextPeriod = "", ""
	}

	s.UpdatedAt = now

	return true
}

func (s *Subscription) Renewed(cal Calendar, now time.Time) {
	start := s.PeriodEnd

	end := cal.Advance(start, s.Period)
	if !end.After(now) {
		start, end = now, cal.Advance(now, s.Period)
	}

	s.PeriodStart, s.PeriodEnd = start, end
	s.Status = Active
	s.Retries = 0
	s.NextAttemptAt = end
	s.RenewingPaymentID = nil
	s.UpdatedAt = now
}

func (s *Subscription) RenewalFailed(delays []time.Duration, now time.Time) {
	s.RenewingPaymentID = nil
	if s.Retries >= len(delays) {
		s.End(now)
		return
	}

	s.Status = PastDue
	s.NextAttemptAt = now.Add(delays[s.Retries])
	s.Retries++
	s.UpdatedAt = now
}

func (s *Subscription) End(now time.Time) {
	s.Status = Ended
	s.CancelAtPeriodEnd = false
	s.NextPlan, s.NextPeriod = "", ""
	s.RenewingPaymentID = nil
	s.Retries = 0
	s.UpdatedAt = now
}
