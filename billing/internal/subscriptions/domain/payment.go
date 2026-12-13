package domain

import (
	"time"
	"uuid"
)

type CheckoutStatus string

const (
	CheckoutOpen    CheckoutStatus = "open"
	CheckoutPaid    CheckoutStatus = "paid"
	CheckoutFailed  CheckoutStatus = "failed"
	CheckoutExpired CheckoutStatus = "expired"
)

type Checkout struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Plan        PlanID
	Period      Period
	Price       Money
	Credit      int64
	Amount      Money
	Status      CheckoutStatus
	Provider    string
	ProviderRef string
	URL         string
	Failure     string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	CompletedAt *time.Time
}

func (c Checkout) EffectiveStatus(now time.Time) CheckoutStatus {
	if c.Status == CheckoutOpen && !now.Before(c.ExpiresAt) {
		return CheckoutExpired
	}

	return c.Status
}

type PaymentKind string

const (
	PaymentCheckout PaymentKind = "checkout"
	PaymentRenewal  PaymentKind = "renewal"
)

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentFailed    PaymentStatus = "failed"
)

type Payment struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Kind        PaymentKind
	Plan        PlanID
	Period      Period
	Amount      Money
	Status      PaymentStatus
	Provider    string
	ProviderRef string
	Failure     string
	CheckoutID  *uuid.UUID
	CreatedAt   time.Time
	SettledAt   *time.Time
}

type Method struct {
	UserID    uuid.UUID
	Provider  string
	Token     string
	Label     string
	CreatedAt time.Time
}
