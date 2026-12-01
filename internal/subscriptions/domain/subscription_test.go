package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
)

var (
	t0  = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	cal = domain.Calendar{}
)

func catalog(t *testing.T) domain.Catalog {
	t.Helper()
	c, err := domain.NewCatalog("USD", []domain.Plan{
		{ID: domain.Free, Limits: domain.Limits{StorageBytes: 128, EditorDaily: 50, ChatDaily: 100}},
		{ID: domain.Plus, Limits: domain.Limits{StorageBytes: 2048, EditorDaily: 150, ChatDaily: 300}, Prices: map[domain.Period]int64{domain.Month: 100, domain.Year: 1000}},
		{ID: domain.Pro, Limits: domain.Limits{StorageBytes: 10240, EditorDaily: 500, ChatDaily: 1000}, Prices: map[domain.Period]int64{domain.Month: 500, domain.Year: 5000}},
	})
	require.NoError(t, err)
	return c
}

func active(plan domain.PlanID, period domain.Period) *domain.Subscription {
	s := domain.Activate(nil, uuid.NewV7(), plan, period, cal, t0)
	return &s
}

func TestCatalogRejectsBadPrices(t *testing.T) {
	_, err := domain.NewCatalog("USD", []domain.Plan{
		{ID: domain.Free, Limits: domain.Limits{StorageBytes: 1}},
		{ID: domain.Plus, Limits: domain.Limits{StorageBytes: 2}, Prices: map[domain.Period]int64{domain.Month: 500, domain.Year: 5000}},
		{ID: domain.Pro, Limits: domain.Limits{StorageBytes: 3}, Prices: map[domain.Period]int64{domain.Month: 100, domain.Year: 1000}},
	})
	require.Error(t, err)

	_, err = domain.NewCatalog("usd", nil)
	require.Error(t, err)
}

func TestQuote(t *testing.T) {
	c := catalog(t)
	half := t0.Add(cal.Advance(t0, domain.Month).Sub(t0) / 2)

	tests := []struct {
		name   string
		sub    *domain.Subscription
		plan   domain.PlanID
		period domain.Period
		at     time.Time
		amount int64
		credit int64
		err    error
	}{
		{name: "new subscriber pays full price", plan: domain.Plus, period: domain.Month, at: t0, amount: 100},
		{name: "free cannot be bought", plan: domain.Free, period: domain.Month, at: t0, err: domain.ErrScheduleOnly},
		{name: "same plan", sub: active(domain.Plus, domain.Month), plan: domain.Plus, period: domain.Month, at: t0, err: domain.ErrSamePlan},
		{name: "upgrade halfway gets half the old price back", sub: active(domain.Plus, domain.Month), plan: domain.Pro, period: domain.Month, at: half, amount: 450, credit: 50},
		{name: "month to year of the same plan is an upgrade", sub: active(domain.Plus, domain.Month), plan: domain.Plus, period: domain.Year, at: t0, amount: 900, credit: 100},
		{name: "downgrade is scheduled", sub: active(domain.Pro, domain.Month), plan: domain.Plus, period: domain.Month, at: t0, err: domain.ErrScheduleOnly},
		{name: "higher plan with shorter period is scheduled", sub: active(domain.Plus, domain.Year), plan: domain.Pro, period: domain.Month, at: t0, err: domain.ErrScheduleOnly},
		{name: "ended subscription pays full price", sub: func() *domain.Subscription { s := active(domain.Pro, domain.Month); s.End(t0); return s }(), plan: domain.Pro, period: domain.Month, at: t0, amount: 500},
		{name: "past due pays full price for any plan", sub: func() *domain.Subscription {
			s := active(domain.Pro, domain.Month)
			s.Status = domain.PastDue
			return s
		}(), plan: domain.Pro, period: domain.Month, at: t0, amount: 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := domain.NewQuote(c, tt.sub, tt.plan, tt.period, tt.at)
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.amount, q.Amount.Amount)
			assert.Equal(t, tt.credit, q.Credit)
			assert.Equal(t, "USD", q.Amount.Currency)
		})
	}
}

func TestRenewalKeepsTheAnchor(t *testing.T) {
	s := active(domain.Plus, domain.Month)
	end := s.PeriodEnd
	require.True(t, s.BeginRenewal(end))
	s.Renewed(cal, end.Add(time.Minute))
	assert.Equal(t, end, s.PeriodStart)
	assert.Equal(t, cal.Advance(end, domain.Month), s.PeriodEnd)
	assert.Equal(t, domain.Active, s.Status)
}

func TestRenewalAppliesScheduledChange(t *testing.T) {
	c := catalog(t)
	s := active(domain.Pro, domain.Year)
	require.NoError(t, s.Schedule(c, domain.Plus, domain.Month, t0))
	assert.Equal(t, domain.Plus, s.NextPlan)
	require.NoError(t, s.Schedule(c, domain.Pro, domain.Year, t0))
	assert.Empty(t, s.NextPlan)
	require.NoError(t, s.Schedule(c, domain.Plus, domain.Month, t0))
	require.True(t, s.BeginRenewal(s.PeriodEnd))
	assert.Equal(t, domain.Plus, s.Plan)
	assert.Equal(t, domain.Month, s.Period)
	assert.Empty(t, s.NextPlan)
}

func TestScheduleRefusesUpgrade(t *testing.T) {
	s := active(domain.Plus, domain.Month)
	require.ErrorIs(t, s.Schedule(catalog(t), domain.Pro, domain.Month, t0), domain.ErrNeedsCheckout)
}

func TestCancelEndsAtPeriodEnd(t *testing.T) {
	s := active(domain.Plus, domain.Month)
	require.NoError(t, s.Cancel(t0))
	assert.Equal(t, domain.Plus, domain.EffectivePlan(s))
	require.NoError(t, s.Resume(t0))
	require.ErrorIs(t, s.Resume(t0), domain.ErrNotCancelled)
	require.NoError(t, s.Cancel(t0))
	assert.False(t, s.BeginRenewal(s.PeriodEnd))
	assert.Equal(t, domain.Ended, s.Status)
	assert.Equal(t, domain.Free, domain.EffectivePlan(s))
}

func TestFailedRenewalsRetryThenEnd(t *testing.T) {
	delays := []time.Duration{time.Hour, 2 * time.Hour}
	s := active(domain.Pro, domain.Month)
	now := s.PeriodEnd

	s.RenewalFailed(delays, now)
	assert.Equal(t, domain.PastDue, s.Status)
	assert.Equal(t, now.Add(time.Hour), s.NextAttemptAt)
	assert.Equal(t, domain.Pro, domain.EffectivePlan(s))

	s.RenewalFailed(delays, now)
	assert.Equal(t, now.Add(2*time.Hour), s.NextAttemptAt)

	s.RenewalFailed(delays, now)
	assert.Equal(t, domain.Ended, s.Status)
	assert.Equal(t, domain.Free, domain.EffectivePlan(s))
}

func TestPastDueCancelEndsNow(t *testing.T) {
	s := active(domain.Pro, domain.Month)
	s.RenewalFailed([]time.Duration{time.Hour}, s.PeriodEnd)
	require.NoError(t, s.Cancel(s.PeriodEnd))
	assert.Equal(t, domain.Ended, s.Status)
}

func TestCalendarOverride(t *testing.T) {
	c := domain.Calendar{Month: time.Minute}
	assert.Equal(t, t0.Add(time.Minute), c.Advance(t0, domain.Month))
	assert.Equal(t, t0.Add(12*time.Minute), c.Advance(t0, domain.Year))
	assert.Equal(t, time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC), cal.Advance(t0, domain.Month))
}
