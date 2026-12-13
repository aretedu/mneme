package mneme

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/billing"
	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
)

const (
	adminHistory   = 50
	maxBatchLookup = 500
)

type adminBilling struct {
	billing *billing.Group
}

var _ console.Billing = adminBilling{}

func billingError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return fmt.Errorf("%w: %w", console.ErrNotFound, err)
	case errors.Is(err, domain.ErrInvalid):
		return fmt.Errorf("%w: %w", console.ErrInvalid, err)
	case errors.Is(err, domain.ErrNoSubscription), errors.Is(err, domain.ErrNotCancelled):
		return &console.StatusError{Message: err.Error()}
	}

	return err
}

func (a adminBilling) Account(ctx context.Context, userID uuid.UUID) (console.BillingAccount, error) {
	svc := a.billing.Service()

	overview, err := svc.Overview(ctx, userID)
	if err != nil {
		return console.BillingAccount{}, billingError(err)
	}

	payments, err := svc.Payments(ctx, userID, adminHistory)
	if err != nil {
		return console.BillingAccount{}, billingError(err)
	}

	checkouts, err := svc.Checkouts(ctx, userID, adminHistory)
	if err != nil {
		return console.BillingAccount{}, billingError(err)
	}

	out := console.BillingAccount{
		Plan: string(overview.Entitlements.Plan),
		Entitlements: &console.Entitlements{
			Plan:          string(overview.Entitlements.Plan),
			StorageBytes:  overview.Entitlements.Limits.StorageBytes,
			AIDailyMicros: overview.Entitlements.Limits.AIDailyMicros,
		},
		Payments:  make([]console.Payment, 0, len(payments)),
		Checkouts: make([]console.Checkout, 0, len(checkouts)),
	}

	if sub := overview.Subscription; sub != nil {
		out.Subscription = &console.Subscription{
			Plan:              string(sub.Plan),
			Period:            string(sub.Period),
			Status:            string(sub.Status),
			PeriodStart:       console.Time(sub.PeriodStart),
			PeriodEnd:         console.Time(sub.PeriodEnd),
			CancelAtPeriodEnd: sub.CancelAtPeriodEnd,
			NextPlan:          string(sub.NextPlan),
			NextPeriod:        string(sub.NextPeriod),
			Retries:           sub.Retries,
			CreatedAt:         console.Time(sub.CreatedAt),
		}
	}

	if overview.Method != nil {
		out.PaymentMethod = overview.Method.Label
	}

	for _, p := range payments {
		out.Payments = append(out.Payments, console.Payment{
			ID:        p.ID.String(),
			Kind:      string(p.Kind),
			Plan:      string(p.Plan),
			Period:    string(p.Period),
			Amount:    p.Amount.Amount,
			Currency:  p.Amount.Currency,
			Status:    string(p.Status),
			Provider:  p.Provider,
			Failure:   p.Failure,
			CreatedAt: console.Time(p.CreatedAt),
			SettledAt: console.OptionalTime(p.SettledAt),
		})
	}

	for _, c := range checkouts {
		out.Checkouts = append(out.Checkouts, console.Checkout{
			ID:          c.ID.String(),
			Plan:        string(c.Plan),
			Period:      string(c.Period),
			Amount:      c.Amount.Amount,
			Currency:    c.Amount.Currency,
			Status:      string(c.Status),
			Failure:     c.Failure,
			CreatedAt:   console.Time(c.CreatedAt),
			CompletedAt: console.OptionalTime(c.CompletedAt),
		})
	}

	return out, nil
}

func (a adminBilling) Plans(ctx context.Context, userIDs []uuid.UUID) (console.Plans, error) {
	if len(userIDs) > maxBatchLookup {
		return console.Plans{}, fmt.Errorf("%w: at most %d user ids", console.ErrInvalid, maxBatchLookup)
	}

	plans, err := a.billing.Service().Plans(ctx, userIDs)
	if err != nil {
		return console.Plans{}, billingError(err)
	}

	out := make(map[string]string, len(plans))
	for id, plan := range plans {
		out[id.String()] = string(plan)
	}

	return console.Plans{Plans: out}, nil
}

func (a adminBilling) GrantPlan(ctx context.Context, userID uuid.UUID, rawPlan string, until time.Time) error {
	plan, err := domain.ParsePlan(rawPlan)
	if err != nil {
		return billingError(err)
	}

	return billingError(a.billing.Service().GrantPlan(ctx, userID, plan, until))
}

func (a adminBilling) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
	return billingError(a.billing.Service().Cancel(ctx, userID))
}

func (a adminBilling) EndSubscriptionNow(ctx context.Context, userID uuid.UUID) error {
	return billingError(a.billing.Service().EndPeriodNow(ctx, userID))
}
