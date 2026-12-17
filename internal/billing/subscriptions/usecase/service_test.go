package usecase_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/fakepay"
	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/nopay"
	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

type memory struct {
	mu        sync.Mutex
	subs      map[uuid.UUID]domain.Subscription
	methods   map[uuid.UUID]domain.Method
	checkouts map[uuid.UUID]domain.Checkout
	payments  map[uuid.UUID]domain.Payment
}

func newMemory() *memory {
	return &memory{
		subs:      map[uuid.UUID]domain.Subscription{},
		methods:   map[uuid.UUID]domain.Method{},
		checkouts: map[uuid.UUID]domain.Checkout{},
		payments:  map[uuid.UUID]domain.Payment{},
	}
}

func (m *memory) InTx(_ context.Context, fn func(usecase.Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	subs, methods, checkouts, payments := clone(m.subs), clone(m.methods), clone(m.checkouts), clone(m.payments)
	if err := fn(memTx{m}); err != nil {
		m.subs, m.methods, m.checkouts, m.payments = subs, methods, checkouts, payments
		return err
	}

	return nil
}

func clone[K comparable, V any](in map[K]V) map[K]V {
	out := make(map[K]V, len(in))
	for k, v := range in {
		out[k] = v
	}

	return out
}

func (m *memory) Subscription(_ context.Context, id uuid.UUID) (*domain.Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return memTx{m}.sub(id), nil
}

func (m *memory) Method(ctx context.Context, id uuid.UUID) (*domain.Method, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return memTx{m}.Method(ctx, id)
}

func (m *memory) Checkout(_ context.Context, userID, id uuid.UUID) (domain.Checkout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	c, ok := m.checkouts[id]
	if !ok || c.UserID != userID {
		return domain.Checkout{}, domain.ErrNotFound
	}

	return c, nil
}

func (m *memory) InsertCheckout(_ context.Context, c domain.Checkout) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checkouts[c.ID] = c

	return nil
}

func (m *memory) Payments(_ context.Context, userID uuid.UUID, limit int) ([]domain.Payment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Payment

	for _, p := range m.payments {
		if p.UserID == userID {
			out = append(out, p)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID.String() > out[j].ID.String() })

	return out[:min(limit, len(out))], nil
}

func (m *memory) Checkouts(_ context.Context, userID uuid.UUID, limit int) ([]domain.Checkout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Checkout

	for _, c := range m.checkouts {
		if c.UserID == userID {
			out = append(out, c)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID.String() > out[j].ID.String() })

	return out[:min(limit, len(out))], nil
}

func (m *memory) Subscriptions(_ context.Context, userIDs []uuid.UUID) ([]domain.Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Subscription

	for _, id := range userIDs {
		if sub, ok := m.subs[id]; ok {
			out = append(out, sub)
		}
	}

	return out, nil
}

func (m *memory) LastPaid(_ context.Context, userID uuid.UUID) (*domain.Payment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var last *domain.Payment

	for _, p := range m.payments {
		if p.UserID != userID || p.Status != domain.PaymentSucceeded || p.SettledAt == nil {
			continue
		}

		if last == nil || p.SettledAt.After(*last.SettledAt) {
			last = &p
		}
	}

	return last, nil
}

func (m *memory) StalePayments(_ context.Context, before time.Time, limit int) ([]domain.Payment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Payment

	for _, p := range m.payments {
		if p.Status == domain.PaymentPending && p.Kind == domain.PaymentRenewal && p.CreatedAt.Before(before) {
			out = append(out, p)
		}
	}

	return out[:min(limit, len(out))], nil
}

func (m *memory) DeleteUser(_ context.Context, userID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var n int64

	if _, ok := m.subs[userID]; ok {
		delete(m.subs, userID)
		n++
	}

	if _, ok := m.methods[userID]; ok {
		delete(m.methods, userID)
		n++
	}

	for id, c := range m.checkouts {
		if c.UserID == userID {
			delete(m.checkouts, id)
			n++
		}
	}

	for id, p := range m.payments {
		if p.UserID == userID {
			delete(m.payments, id)
			n++
		}
	}

	return n, nil
}

type memTx struct{ m *memory }

func (t memTx) sub(id uuid.UUID) *domain.Subscription {
	s, ok := t.m.subs[id]
	if !ok {
		return nil
	}

	return &s
}

func (t memTx) LockSubscription(_ context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return t.sub(id), nil
}

func (t memTx) SaveSubscription(_ context.Context, s domain.Subscription) error {
	t.m.subs[s.UserID] = s
	return nil
}

func (t memTx) ClaimDue(_ context.Context, now time.Time, limit int) ([]domain.Subscription, error) {
	var out []domain.Subscription

	for _, s := range t.m.subs {
		if s.Current() && s.RenewingPaymentID == nil && !s.NextAttemptAt.After(now) {
			out = append(out, s)
		}
	}

	return out[:min(limit, len(out))], nil
}

func (t memTx) LockCheckout(_ context.Context, id uuid.UUID) (domain.Checkout, error) {
	c, ok := t.m.checkouts[id]
	if !ok {
		return domain.Checkout{}, domain.ErrNotFound
	}

	return c, nil
}

func (t memTx) SaveCheckout(_ context.Context, c domain.Checkout) error {
	t.m.checkouts[c.ID] = c
	return nil
}

func (t memTx) LockPayment(_ context.Context, id uuid.UUID) (domain.Payment, error) {
	p, ok := t.m.payments[id]
	if !ok {
		return domain.Payment{}, domain.ErrNotFound
	}

	return p, nil
}

func (t memTx) InsertPayment(_ context.Context, p domain.Payment) error {
	t.m.payments[p.ID] = p
	return nil
}

func (t memTx) SavePayment(_ context.Context, p domain.Payment) error {
	t.m.payments[p.ID] = p
	return nil
}

func (t memTx) Method(_ context.Context, id uuid.UUID) (*domain.Method, error) {
	m, ok := t.m.methods[id]
	if !ok {
		return nil, nil
	}

	return &m, nil
}

func (t memTx) SaveMethod(_ context.Context, m domain.Method) error {
	t.m.methods[m.UserID] = m
	return nil
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type harness struct {
	svc      *usecase.Service
	repo     *memory
	provider *fakepay.Provider
	settings usecase.Settings
	clock    *clock
	user     uuid.UUID
}

func setup(t *testing.T) *harness {
	t.Helper()
	cat, err := domain.NewCatalog("USD", []domain.Plan{
		{ID: domain.Free, Limits: domain.Limits{StorageBytes: 128, AIDailyMicros: 10000}},
		{ID: domain.Plus, Limits: domain.Limits{StorageBytes: 2048, AIDailyMicros: 30000}, Prices: map[domain.Period]int64{domain.Month: 100, domain.Year: 1000}},
		{ID: domain.Pro, Limits: domain.Limits{StorageBytes: 10240, AIDailyMicros: 100000}, Prices: map[domain.Period]int64{domain.Month: 500, domain.Year: 5000}},
	})
	require.NoError(t, err)
	provider, err := fakepay.New("test-secret-0123456789")
	require.NoError(t, err)
	h := &harness{repo: newMemory(), provider: provider, clock: &clock{now: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}, user: uuid.NewV7()}
	h.settings = usecase.Settings{
		Catalog:       cat,
		Calendar:      domain.Calendar{},
		RetryDelays:   []time.Duration{24 * time.Hour, 72 * time.Hour},
		CheckoutTTL:   30 * time.Minute,
		ReturnURL:     "http://localhost/billing",
		PendingAfter:  time.Hour,
		RenewalBatch:  10,
		RenewalPeriod: time.Minute,
	}
	h.svc = usecase.NewService(h.settings, h.repo, provider, h.clock.Now)

	return h
}

func (h *harness) pay(t *testing.T, plan domain.PlanID, period domain.Period, card string) domain.Checkout {
	t.Helper()
	ctx := context.Background()
	c, err := h.svc.StartCheckout(ctx, h.user, plan, period)
	require.NoError(t, err)
	assert.Equal(t, "/billing/fake-checkout/"+c.ID.String(), c.URL)
	h.webhook(t, c.ID, card)
	got, err := h.svc.Checkout(ctx, h.user, c.ID)
	require.NoError(t, err)

	return got
}

func (h *harness) webhook(t *testing.T, checkoutID uuid.UUID, card string) {
	t.Helper()
	body := fakeEvent(t, checkoutID, card)
	header := http.Header{}
	header.Set(fakepay.SignatureHeader, h.provider.Sign(body))
	require.NoError(t, h.svc.HandleWebhook(context.Background(), fakepay.Name, header, body))
}

func fakeEvent(t *testing.T, checkoutID uuid.UUID, card string) []byte {
	t.Helper()

	event := map[string]any{"type": "checkout.paid", "checkoutId": checkoutID, "ref": "ref-" + card, "method": map[string]string{"token": "fake_pm_" + card[len(card)-4:] + "_x", "label": "Visa •••• " + card[len(card)-4:]}}
	if card == "4000000000000002" {
		event = map[string]any{"type": "checkout.failed", "checkoutId": checkoutID, "ref": "ref", "failure": "card_declined"}
	}

	body, err := json.Marshal(event)
	require.NoError(t, err)

	return body
}

func (h *harness) entitlements(t *testing.T) usecase.Entitlements {
	t.Helper()
	e, err := h.svc.Entitlements(context.Background(), h.user)
	require.NoError(t, err)

	return e
}

func (h *harness) sub(t *testing.T) domain.Subscription {
	t.Helper()
	s, err := h.repo.Subscription(context.Background(), h.user)
	require.NoError(t, err)
	require.NotNil(t, s)

	return *s
}

func TestFreeByDefault(t *testing.T) {
	h := setup(t)
	e := h.entitlements(t)
	assert.Equal(t, domain.Free, e.Plan)
	assert.EqualValues(t, 128, e.Limits.StorageBytes)
}

func TestCheckoutActivatesPlan(t *testing.T) {
	h := setup(t)
	c := h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	assert.Equal(t, domain.CheckoutPaid, c.Status)
	assert.Equal(t, domain.Plus, h.entitlements(t).Plan)

	h.webhook(t, c.ID, "4242424242424242")
	payments, err := h.svc.Payments(context.Background(), h.user, 10)
	require.NoError(t, err)
	require.Len(t, payments, 1, "a repeated webhook must not pay twice")
	assert.EqualValues(t, 100, payments[0].Amount.Amount)

	o, err := h.svc.Overview(context.Background(), h.user)
	require.NoError(t, err)
	require.NotNil(t, o.Method)
	assert.Equal(t, "Visa •••• 4242", o.Method.Label)
}

func TestDeclinedCheckoutKeepsFree(t *testing.T) {
	h := setup(t)
	c := h.pay(t, domain.Pro, domain.Month, "4000000000000002")
	assert.Equal(t, domain.CheckoutFailed, c.Status)
	assert.Equal(t, "card_declined", c.Failure)
	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
}

func TestBadSignatureIsRejected(t *testing.T) {
	h := setup(t)
	c, err := h.svc.StartCheckout(context.Background(), h.user, domain.Plus, domain.Month)
	require.NoError(t, err)
	header := http.Header{}
	header.Set(fakepay.SignatureHeader, "00")
	err = h.svc.HandleWebhook(context.Background(), fakepay.Name, header, fakeEvent(t, c.ID, "4242424242424242"))
	require.ErrorIs(t, err, domain.ErrInvalid)
	err = h.svc.HandleWebhook(context.Background(), "stripe", header, nil)
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestRenewalCharges(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	end := h.sub(t).PeriodEnd

	h.clock.now = end.Add(-time.Minute)
	n, err := h.svc.RenewDue(context.Background())
	require.NoError(t, err)
	assert.Zero(t, n)

	h.clock.now = end.Add(time.Minute)
	n, err = h.svc.RenewDue(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	s := h.sub(t)
	assert.Equal(t, domain.Active, s.Status)
	assert.Equal(t, end, s.PeriodStart)
	assert.Nil(t, s.RenewingPaymentID)

	payments, err := h.svc.Payments(context.Background(), h.user, 10)
	require.NoError(t, err)
	require.Len(t, payments, 2)
}

func TestDeclinedRenewalsEndTheSubscription(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Pro, domain.Month, "4000000000000341")
	ctx := context.Background()

	h.clock.now = h.sub(t).PeriodEnd
	_, err := h.svc.RenewDue(ctx)
	require.NoError(t, err)
	s := h.sub(t)
	assert.Equal(t, domain.PastDue, s.Status)
	assert.Equal(t, domain.Pro, h.entitlements(t).Plan, "past due keeps the plan while retrying")

	h.clock.now = s.NextAttemptAt
	_, err = h.svc.RenewDue(ctx)
	require.NoError(t, err)
	h.clock.now = h.sub(t).NextAttemptAt
	_, err = h.svc.RenewDue(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.Ended, h.sub(t).Status)
	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
}

func TestPastDueRecoversThroughCheckout(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Pro, domain.Month, "4000000000000341")
	h.clock.now = h.sub(t).PeriodEnd
	_, err := h.svc.RenewDue(context.Background())
	require.NoError(t, err)

	q, err := h.svc.Quote(context.Background(), h.user, domain.Pro, domain.Month)
	require.NoError(t, err)
	assert.EqualValues(t, 500, q.Amount.Amount)
	c := h.pay(t, domain.Pro, domain.Month, "4242424242424242")
	assert.Equal(t, domain.CheckoutPaid, c.Status)
	s := h.sub(t)
	assert.Equal(t, domain.Active, s.Status)
	assert.Zero(t, s.Retries)
}

func TestUpgradeChargesTheDifference(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	s := h.sub(t)
	h.clock.now = s.PeriodStart.Add(s.PeriodEnd.Sub(s.PeriodStart) / 2)
	c := h.pay(t, domain.Pro, domain.Month, "4242424242424242")
	assert.EqualValues(t, 50, c.Credit)
	assert.EqualValues(t, 450, c.Amount.Amount)
	assert.Equal(t, domain.Pro, h.entitlements(t).Plan)
	assert.Equal(t, h.clock.now, h.sub(t).PeriodStart)
}

func TestCancelThenRenewalEnds(t *testing.T) {
	h := setup(t)
	ctx := context.Background()
	h.pay(t, domain.Plus, domain.Year, "4242424242424242")
	require.NoError(t, h.svc.Cancel(ctx, h.user))
	assert.Equal(t, domain.Plus, h.entitlements(t).Plan)
	require.NoError(t, h.svc.EndPeriodNow(ctx, h.user))
	assert.Equal(t, domain.Ended, h.sub(t).Status)
	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
	require.ErrorIs(t, h.svc.Cancel(ctx, h.user), domain.ErrNoSubscription)
}

func TestScheduledDowngradeAppliesAtRenewal(t *testing.T) {
	h := setup(t)
	ctx := context.Background()
	h.pay(t, domain.Pro, domain.Month, "4242424242424242")
	require.NoError(t, h.svc.Schedule(ctx, h.user, domain.Plus, domain.Month))
	assert.Equal(t, domain.Pro, h.entitlements(t).Plan)
	require.NoError(t, h.svc.EndPeriodNow(ctx, h.user))
	assert.Equal(t, domain.Plus, h.entitlements(t).Plan)
	payments, err := h.svc.Payments(ctx, h.user, 10)
	require.NoError(t, err)
	require.Len(t, payments, 2)

	var renewal domain.Payment

	for _, p := range payments {
		if p.Kind == domain.PaymentRenewal {
			renewal = p
		}
	}

	assert.EqualValues(t, 100, renewal.Amount.Amount)
	assert.Equal(t, domain.PaymentSucceeded, renewal.Status)
}

func TestExpiredCheckoutStatus(t *testing.T) {
	h := setup(t)
	c, err := h.svc.StartCheckout(context.Background(), h.user, domain.Plus, domain.Month)
	require.NoError(t, err)
	h.clock.now = c.ExpiresAt
	got, err := h.svc.Checkout(context.Background(), h.user, c.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.CheckoutExpired, got.Status)
	_, err = h.svc.Checkout(context.Background(), uuid.NewV7(), c.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDeleteUserData(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	n, err := h.svc.DeleteUserData(context.Background(), h.user)
	require.NoError(t, err)
	assert.EqualValues(t, 4, n)
	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
}

func TestOverviewShowsLastSucceededPayment(t *testing.T) {
	h := setup(t)
	ctx := context.Background()
	o, err := h.svc.Overview(ctx, h.user)
	require.NoError(t, err)
	assert.Nil(t, o.LastPayment)

	h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	o, err = h.svc.Overview(ctx, h.user)
	require.NoError(t, err)
	require.NotNil(t, o.LastPayment)
	assert.Equal(t, domain.PaymentCheckout, o.LastPayment.Kind)
	assert.EqualValues(t, 100, o.LastPayment.Amount.Amount)

	h.clock.now = h.clock.now.Add(time.Hour)
	require.NoError(t, h.svc.EndPeriodNow(ctx, h.user))
	o, err = h.svc.Overview(ctx, h.user)
	require.NoError(t, err)
	require.NotNil(t, o.LastPayment)
	assert.Equal(t, domain.PaymentRenewal, o.LastPayment.Kind)
}

type recorded struct {
	mu    sync.Mutex
	kinds []string
}

func (r *recorded) Record(_ context.Context, _ uuid.UUID, kind string, _ audit.Subject, _ map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.kinds = append(r.kinds, kind)
}

func TestGrantPlanEndsWithoutCharge(t *testing.T) {
	h := setup(t)
	events := &recorded{}
	h.svc.UseAudit(events)
	ctx := context.Background()
	until := h.clock.now.Add(10 * 24 * time.Hour)

	require.NoError(t, h.svc.GrantPlan(ctx, h.user, domain.Pro, until))

	e, err := h.svc.Entitlements(ctx, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.Pro, e.Plan)

	plans, err := h.svc.Plans(ctx, []uuid.UUID{h.user, uuid.NewV7()})
	require.NoError(t, err)
	assert.Equal(t, domain.Pro, plans[h.user])
	assert.Len(t, plans, 2)

	h.clock.now = until.Add(time.Minute)
	_, err = h.svc.RenewDue(ctx)
	require.NoError(t, err)

	e, err = h.svc.Entitlements(ctx, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.Free, e.Plan)

	payments, err := h.svc.Payments(ctx, h.user, 10)
	require.NoError(t, err)
	assert.Empty(t, payments)
	assert.Equal(t, []string{"plan_granted"}, events.kinds)
}

func TestGrantPlanRejectsBadInput(t *testing.T) {
	h := setup(t)
	ctx := context.Background()

	require.ErrorIs(t, h.svc.GrantPlan(ctx, h.user, domain.Free, h.clock.now.Add(time.Hour)), domain.ErrInvalid)
	require.ErrorIs(t, h.svc.GrantPlan(ctx, h.user, domain.Plus, h.clock.now.Add(-time.Hour)), domain.ErrInvalid)
}

func TestCheckoutIsAudited(t *testing.T) {
	h := setup(t)
	events := &recorded{}
	h.svc.UseAudit(events)

	h.pay(t, domain.Plus, domain.Month, "4242424242424242")
	require.NoError(t, h.svc.Cancel(context.Background(), h.user))

	list, err := h.svc.Checkouts(context.Background(), h.user, 10)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, domain.CheckoutPaid, list[0].Status)
	assert.Equal(t, []string{"checkout_started", "checkout_paid", "cancelled"}, events.kinds)
}

func (h *harness) closeSales() {
	h.svc = usecase.NewService(h.settings, h.repo, nopay.Provider{}, h.clock.Now)
}

func TestClosedSalesRefuseCheckoutsAndWebhooks(t *testing.T) {
	h := setup(t)
	open, err := h.svc.StartCheckout(context.Background(), h.user, domain.Pro, domain.Month)
	require.NoError(t, err)
	h.closeSales()

	_, err = h.svc.StartCheckout(context.Background(), h.user, domain.Pro, domain.Month)
	require.ErrorIs(t, err, domain.ErrSalesClosed)
	require.Len(t, h.repo.checkouts, 1)

	body := fakeEvent(t, open.ID, "4242424242424242")
	header := http.Header{}
	header.Set(fakepay.SignatureHeader, h.provider.Sign(body))

	for _, name := range []string{fakepay.Name, nopay.Name} {
		require.ErrorIs(t, h.svc.HandleWebhook(context.Background(), name, header, body), domain.ErrInvalid)
	}

	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
}

func TestClosedSalesEndPlansInsteadOfRenewingThem(t *testing.T) {
	h := setup(t)
	h.pay(t, domain.Pro, domain.Month, "4242424242424242")
	h.closeSales()
	assert.Equal(t, domain.Pro, h.entitlements(t).Plan)

	h.clock.now = h.sub(t).PeriodEnd
	n, err := h.svc.RenewDue(context.Background())
	require.NoError(t, err)
	assert.Zero(t, n)
	assert.Equal(t, domain.Ended, h.sub(t).Status)
	assert.Equal(t, domain.Free, h.entitlements(t).Plan)
}

func TestPlansCanBeGrantedWhileSalesAreClosed(t *testing.T) {
	h := setup(t)
	h.closeSales()
	require.NoError(t, h.svc.GrantPlan(context.Background(), h.user, domain.Plus, h.clock.now.AddDate(0, 1, 0)))
	assert.Equal(t, domain.Plus, h.entitlements(t).Plan)
}
