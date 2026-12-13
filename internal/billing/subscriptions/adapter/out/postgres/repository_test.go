package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
	"github.com/aretedu/mneme/kit/pgtest"
)

func repo(t *testing.T) *postgres.Repository {
	t.Helper()
	return postgres.NewRepository(pgtest.New(t, "MNEME_SUBSCRIPTIONS_TEST_DATABASE_URL", "billing", "migrations"))
}

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func TestSubscriptionRoundTrip(t *testing.T) {
	r := repo(t)
	ctx := context.Background()
	user := uuid.NewV7()

	got, err := r.Subscription(ctx, user)
	require.NoError(t, err)
	assert.Nil(t, got)

	s := domain.Activate(nil, user, domain.Plus, domain.Month, domain.Calendar{}, now)
	s.NextPlan, s.NextPeriod = domain.Plus, domain.Year
	paymentID := uuid.NewV7()
	s.RenewingPaymentID = &paymentID
	require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error { return tx.SaveSubscription(ctx, s) }))

	got, err = r.Subscription(ctx, user)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, s.Plan, got.Plan)
	assert.Equal(t, s.NextPeriod, got.NextPeriod)
	assert.True(t, s.PeriodEnd.Equal(got.PeriodEnd))
	require.NotNil(t, got.RenewingPaymentID)
	assert.Equal(t, paymentID, *got.RenewingPaymentID)
}

func TestSubscriptionsByUsers(t *testing.T) {
	r := repo(t)
	ctx := context.Background()
	with, without := uuid.NewV7(), uuid.NewV7()

	s := domain.Activate(nil, with, domain.Pro, domain.Month, domain.Calendar{}, now)
	require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error { return tx.SaveSubscription(ctx, s) }))

	got, err := r.Subscriptions(ctx, []uuid.UUID{with, without})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, with, got[0].UserID)
	assert.Equal(t, domain.Pro, got[0].Plan)
}

func TestClaimDueSkipsLockedRows(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	for range 3 {
		s := domain.Activate(nil, uuid.NewV7(), domain.Pro, domain.Month, domain.Calendar{}, now)
		s.NextAttemptAt = now.Add(-time.Minute)
		require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error { return tx.SaveSubscription(ctx, s) }))
	}

	later := domain.Activate(nil, uuid.NewV7(), domain.Pro, domain.Month, domain.Calendar{}, now)
	require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error { return tx.SaveSubscription(ctx, later) }))

	hold := make(chan struct{})
	held := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		_ = r.InTx(ctx, func(tx usecase.Tx) error {
			subs, err := tx.ClaimDue(ctx, now, 2)
			held <- len(subs)
			<-hold

			return err
		})
	})
	assert.Equal(t, 2, <-held)

	var second []domain.Subscription
	require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error {
		var err error
		second, err = tx.ClaimDue(ctx, now, 10)

		return err
	}))
	close(hold)
	wg.Wait()
	assert.Len(t, second, 1, "rows locked by another worker and future rows are skipped")
}

func TestCheckoutsPaymentsAndDelete(t *testing.T) {
	r := repo(t)
	ctx := context.Background()
	user := uuid.NewV7()
	usd := func(n int64) domain.Money { return domain.Money{Amount: n, Currency: "USD"} }

	c := domain.Checkout{
		ID: uuid.NewV7(), UserID: user, Plan: domain.Pro, Period: domain.Year, Price: usd(5000), Credit: 40, Amount: usd(4960),
		Status: domain.CheckoutOpen, Provider: "fake", ProviderRef: "cs", URL: "/billing/fake-checkout/x", CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}
	require.NoError(t, r.InsertCheckout(ctx, c))
	_, err := r.Checkout(ctx, uuid.NewV7(), c.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	checkoutID := c.ID
	pending := domain.Payment{
		ID: uuid.NewV7(), UserID: user, Kind: domain.PaymentRenewal, Plan: domain.Pro, Period: domain.Year, Amount: usd(5000),
		Status: domain.PaymentPending, Provider: "fake", CreatedAt: now.Add(-2 * time.Hour),
	}
	require.NoError(t, r.InTx(ctx, func(tx usecase.Tx) error {
		locked, err := tx.LockCheckout(ctx, c.ID)
		if err != nil {
			return err
		}

		locked.Status, locked.CompletedAt = domain.CheckoutPaid, &now
		if err := tx.SaveCheckout(ctx, locked); err != nil {
			return err
		}

		if err := tx.InsertPayment(ctx, domain.Payment{
			ID: uuid.NewV7(), UserID: user, Kind: domain.PaymentCheckout, Plan: domain.Pro, Period: domain.Year,
			Amount: usd(4960), Status: domain.PaymentSucceeded, Provider: "fake", ProviderRef: "ch", CheckoutID: &checkoutID, CreatedAt: now, SettledAt: &now,
		}); err != nil {
			return err
		}

		if err := tx.InsertPayment(ctx, pending); err != nil {
			return err
		}

		return tx.SaveMethod(ctx, domain.Method{UserID: user, Provider: "fake", Token: "fake_pm_4242_x", Label: "Visa •••• 4242", CreatedAt: now})
	}))

	listed, err := r.Checkouts(ctx, user, 10)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, c.ID, listed[0].ID)

	got, err := r.Checkout(ctx, user, c.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.CheckoutPaid, got.Status)
	assert.EqualValues(t, 4960, got.Amount.Amount)
	require.NotNil(t, got.CompletedAt)

	payments, err := r.Payments(ctx, user, 10)
	require.NoError(t, err)
	require.Len(t, payments, 2)
	last, err := r.LastPaid(ctx, user)
	require.NoError(t, err)
	require.NotNil(t, last)
	assert.EqualValues(t, 4960, last.Amount.Amount)
	stale, err := r.StalePayments(ctx, now.Add(-time.Hour), 10)
	require.NoError(t, err)
	require.Len(t, stale, 1)
	assert.Equal(t, pending.ID, stale[0].ID)

	method, err := r.Method(ctx, user)
	require.NoError(t, err)
	require.NotNil(t, method)
	assert.Equal(t, "fake_pm_4242_x", method.Token)

	n, err := r.DeleteUser(ctx, user)
	require.NoError(t, err)
	assert.EqualValues(t, 4, n)
	payments, err = r.Payments(ctx, user, 10)
	require.NoError(t, err)
	assert.Empty(t, payments)
	last, err = r.LastPaid(ctx, user)
	require.NoError(t, err)
	assert.Nil(t, last)
}
