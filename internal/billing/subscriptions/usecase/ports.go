package usecase

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
)

type Clock func() time.Time

type Provider interface {
	Name() string
	CreateCheckout(ctx context.Context, req CheckoutRequest) (CheckoutSession, error)
	Charge(ctx context.Context, req ChargeRequest) (ChargeResult, error)
	ParseWebhook(header http.Header, body []byte) (Event, error)
	ForgetMethod(ctx context.Context, token string) error
}

type CheckoutRequest struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Amount      domain.Money
	Description string
	ReturnURL   string
	ExpiresAt   time.Time
}

type CheckoutSession struct {
	Ref string
	URL string
}

type ChargeRequest struct {
	PaymentID   uuid.UUID
	UserID      uuid.UUID
	Token       string
	Amount      domain.Money
	Description string
}

type ChargeStatus string

const (
	ChargeSucceeded ChargeStatus = "succeeded"
	ChargeFailed    ChargeStatus = "failed"
	ChargePending   ChargeStatus = "pending"
)

type ChargeResult struct {
	Ref     string
	Status  ChargeStatus
	Failure string
}

type EventKind string

const (
	EventCheckoutPaid    EventKind = "checkout.paid"
	EventCheckoutFailed  EventKind = "checkout.failed"
	EventChargeSucceeded EventKind = "charge.succeeded"
	EventChargeFailed    EventKind = "charge.failed"
)

type Event struct {
	Kind        EventKind
	CheckoutID  uuid.UUID
	PaymentID   uuid.UUID
	Ref         string
	MethodToken string
	MethodLabel string
	Failure     string
}

type Repository interface {
	InTx(ctx context.Context, fn func(Tx) error) error
	Subscription(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error)
	Method(ctx context.Context, userID uuid.UUID) (*domain.Method, error)
	Checkout(ctx context.Context, userID, id uuid.UUID) (domain.Checkout, error)
	InsertCheckout(ctx context.Context, c domain.Checkout) error
	Payments(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Payment, error)
	LastPaid(ctx context.Context, userID uuid.UUID) (*domain.Payment, error)
	StalePayments(ctx context.Context, before time.Time, limit int) ([]domain.Payment, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error)
	Checkouts(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Checkout, error)
	Subscriptions(ctx context.Context, userIDs []uuid.UUID) ([]domain.Subscription, error)
}

type Tx interface {
	LockSubscription(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error)
	SaveSubscription(ctx context.Context, s domain.Subscription) error
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]domain.Subscription, error)
	LockCheckout(ctx context.Context, id uuid.UUID) (domain.Checkout, error)
	SaveCheckout(ctx context.Context, c domain.Checkout) error
	LockPayment(ctx context.Context, id uuid.UUID) (domain.Payment, error)
	InsertPayment(ctx context.Context, p domain.Payment) error
	SavePayment(ctx context.Context, p domain.Payment) error
	Method(ctx context.Context, userID uuid.UUID) (*domain.Method, error)
	SaveMethod(ctx context.Context, m domain.Method) error
}
