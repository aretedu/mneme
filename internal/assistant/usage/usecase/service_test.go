package usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/usage/adapter/meter"
	"github.com/aretedu/mneme/internal/assistant/usage/domain"
	"github.com/aretedu/mneme/internal/assistant/usage/usecase"
	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/audit"
)

type key struct {
	user uuid.UUID
	day  time.Time
}

type memRepo struct {
	mu    sync.Mutex
	spent map[key]int64
	total map[time.Time]int64
	calls []domain.Call
	fail  error
}

func (m *memRepo) AddCall(_ context.Context, c domain.Call) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calls = append(m.calls, c)

	return m.fail
}

func (m *memRepo) Calls(_ context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.Call, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Call

	for i := len(m.calls) - 1; i >= 0 && len(out) < limit; i-- {
		if c := m.calls[i]; c.UserID == userID && c.At.Before(before) {
			out = append(out, c)
		}
	}

	return out, nil
}

func (m *memRepo) Days(_ context.Context, userID uuid.UUID, since time.Time) ([]domain.DayUsage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.DayUsage

	for k, v := range m.spent {
		if k.user == userID && !k.day.Before(since) {
			out = append(out, domain.DayUsage{Day: k.day, Micros: v})
		}
	}

	return out, nil
}

func (m *memRepo) Tokens(_ context.Context, userID uuid.UUID, since time.Time) (domain.Tokens, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out domain.Tokens

	for _, c := range m.calls {
		if c.UserID == userID && !c.At.Before(since) {
			out.Input += int64(c.InputTokens)
			out.Output += int64(c.OutputTokens)
		}
	}

	return out, nil
}

func (m *memRepo) ResetDay(_ context.Context, userID uuid.UUID, day time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.spent[key{userID, day}]; !ok {
		return 0, nil
	}

	delete(m.spent, key{userID, day})

	return 1, nil
}

func (m *memRepo) DeleteCallsBefore(_ context.Context, at time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept := m.calls[:0]
	for _, c := range m.calls {
		if !c.At.Before(at) {
			kept = append(kept, c)
		}
	}

	n := len(m.calls) - len(kept)
	m.calls = kept

	return n, nil
}

func (m *memRepo) Add(_ context.Context, userID uuid.UUID, day time.Time, micros int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.fail != nil {
		return m.fail
	}

	m.spent[key{userID, day}] += micros
	m.total[day] += micros

	return nil
}

func (m *memRepo) Spent(_ context.Context, userID uuid.UUID, day time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.spent[key{userID, day}], m.fail
}

func (m *memRepo) Total(_ context.Context, day time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.total[day], m.fail
}

func (m *memRepo) DeleteUser(_ context.Context, userID uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0

	for k := range m.spent {
		if k.user == userID {
			delete(m.spent, k)
			n++
		}
	}

	return n, nil
}

func (m *memRepo) DeleteBefore(_ context.Context, day time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0

	for k := range m.spent {
		if k.day.Before(day) {
			delete(m.spent, k)
			n++
		}
	}

	return n, nil
}

type fakeAgent struct {
	out ai.Outcome
	err error
}

func (f fakeAgent) Run(context.Context, ai.Task) (ai.Outcome, error) { return f.out, f.err }

type fakeClassifier struct{ v ai.Verdict }

func (f fakeClassifier) Classify(context.Context, ai.Classification) (ai.Verdict, error) {
	return f.v, nil
}

func setup(t *testing.T, budget int64) (*usecase.Service, *memRepo, *time.Time) {
	t.Helper()
	return setupTotal(t, budget, 1_000_000_000)
}

func setupTotal(t *testing.T, budget, total int64) (*usecase.Service, *memRepo, *time.Time) {
	t.Helper()
	prices, err := domain.ParsePrices("claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10,jev=0.042/0", "2/10")
	require.NoError(t, err)
	repo := &memRepo{spent: map[key]int64{}, total: map[time.Time]int64{}}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	svc := usecase.NewService(repo, prices, func(context.Context, uuid.UUID) int64 { return budget }, total, func() time.Time { return now })

	return svc, repo, &now
}

func TestCallsChargeTheBoundUserUntilTheBudgetIsUsed(t *testing.T) {
	svc, _, _ := setup(t, 10000)
	user := uuid.NewV7()
	agent := meter.Agent(fakeAgent{out: ai.Outcome{Model: "claude-haiku-5-5", Usage: ai.Usage{InputTokens: 24000, OutputTokens: 1000}}}, svc, "claude-haiku-5-5")
	gate := meter.Classifier(fakeClassifier{v: ai.Verdict{Model: "jev-1.14.0", InputTokens: 500}}, svc, "jev-1.14.0")

	ctx, ok, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.True(t, ok)
	_, err = gate.Classify(ctx, ai.Classification{})
	require.NoError(t, err)
	_, err = agent.Run(ctx, ai.Task{})
	require.NoError(t, err)

	status, err := svc.Status(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, 29, status.Percent)
	require.False(t, status.Exhausted)
	require.Equal(t, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC), status.ResetsAt)

	for range 3 {
		_, err = agent.Run(ctx, ai.Task{})
		require.NoError(t, err)
	}

	status, err = svc.Status(context.Background(), user)
	require.NoError(t, err)
	require.True(t, status.Exhausted)
	require.Equal(t, 100, status.Percent)
	_, ok, err = svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestStrongerModelCostsMoreAndUnknownModelsPayTheFallback(t *testing.T) {
	svc, repo, now := setup(t, 1_000_000)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)

	meter.Agent(fakeAgent{out: ai.Outcome{Model: "claude-sonnet-5-5", Usage: ai.Usage{InputTokens: 1000, OutputTokens: 100}}}, svc, "x").Run(ctx, ai.Task{})
	meter.Agent(fakeAgent{out: ai.Outcome{Usage: ai.Usage{InputTokens: 1000, OutputTokens: 100}}}, svc, "claude-opus-5-5").Run(ctx, ai.Task{})
	require.Equal(t, int64(6000), repo.spent[key{user, domain.Day(*now)}])
}

func TestFailedCallsStillPayForTheirTokens(t *testing.T) {
	svc, repo, now := setup(t, 10000)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)

	_, err = meter.Agent(fakeAgent{out: ai.Outcome{Model: "claude-haiku-5-5", Usage: ai.Usage{InputTokens: 1000}}, err: ai.ErrRefused}, svc, "claude-haiku-5-5").Run(ctx, ai.Task{})
	require.ErrorIs(t, err, ai.ErrRefused)
	require.Equal(t, int64(100), repo.spent[key{user, domain.Day(*now)}])
}

func TestCallsWithoutABoundUserAreFree(t *testing.T) {
	svc, repo, _ := setup(t, 10000)
	_, err := meter.Agent(fakeAgent{out: ai.Outcome{Model: "claude-haiku-5-5", Usage: ai.Usage{InputTokens: 9999}}}, svc, "").Run(context.Background(), ai.Task{})
	require.NoError(t, err)
	require.Empty(t, repo.spent)
}

func TestNewDayStartsFromZeroAndCleanupKeepsRecentDays(t *testing.T) {
	svc, repo, now := setup(t, 100)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	svc.Charge(ctx, "claude-haiku-5-5", domain.Spend{Input: 5000, Output: 0})
	_, ok, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.False(t, ok)

	*now = now.Add(24 * time.Hour)
	_, ok, err = svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.True(t, ok)

	*now = now.Add(40 * 24 * time.Hour)
	n, err := svc.Cleanup(context.Background(), 35*24*time.Hour, 35*24*time.Hour)
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Empty(t, repo.spent)
}

func TestBrokenStoreFailsTheCheck(t *testing.T) {
	svc, repo, _ := setup(t, 100)
	repo.fail = errors.New("down")
	_, ok, err := svc.Begin(context.Background(), uuid.NewV7())
	require.Error(t, err)
	require.False(t, ok)
}

func TestDeleteUserData(t *testing.T) {
	svc, _, _ := setup(t, 100)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	svc.Charge(ctx, "jev", domain.Spend{Input: 3000, Output: 0})
	n, err := svc.DeleteUserData(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, 1, n)
}

type kinds struct{ got []string }

func (k *kinds) Record(_ context.Context, _ uuid.UUID, kind string, _ audit.Subject, _ map[string]any) {
	k.got = append(k.got, kind)
}

func TestCallsAreRecordedWithTokensAndFeature(t *testing.T) {
	svc, repo, now := setup(t, 1_000_000)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)

	_, err = meter.Classifier(fakeClassifier{v: ai.Verdict{Model: "jev", InputTokens: 300}}, svc, "jev").Classify(ctx, ai.Classification{})
	require.NoError(t, err)
	_, err = meter.Agent(fakeAgent{out: ai.Outcome{Model: "claude-haiku-5-5", Usage: ai.Usage{InputTokens: 1000, OutputTokens: 200}}}, svc, "x").Run(ctx, ai.Task{})
	require.NoError(t, err)

	calls, err := svc.Calls(context.Background(), user, time.Time{}, 0)
	require.NoError(t, err)
	require.Len(t, calls, 2)
	require.Equal(t, usecase.FeatureChat, calls[0].Feature)
	require.Equal(t, 200, calls[0].OutputTokens)
	require.Equal(t, usecase.FeatureJev, calls[1].Feature)

	report, err := svc.Report(context.Background(), user, 7)
	require.NoError(t, err)
	require.Equal(t, int64(1_000_000), report.DailyLimit)
	require.Equal(t, repo.spent[key{user, domain.Day(*now)}], report.Today)
	require.Equal(t, domain.Tokens{Input: 1300, Output: 200}, report.Tokens)
}

func TestResetTodayClearsTheBudget(t *testing.T) {
	svc, _, _ := setup(t, 100)
	events := &kinds{}
	svc.UseAudit(events)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	svc.Charge(ctx, "claude-haiku-5-5", domain.Spend{Input: 5000, Output: 0})

	_, ok, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.False(t, ok)

	require.NoError(t, svc.ResetToday(context.Background(), user))
	_, ok, err = svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []string{"ai_budget_reset"}, events.got)
}

func TestTotalStopsEveryoneUntilTheNextDay(t *testing.T) {
	svc, _, now := setupTotal(t, 1000, 1500)
	spend := func(user uuid.UUID, tokens int) {
		ctx, ok, err := svc.Begin(context.Background(), user)
		require.NoError(t, err)
		require.True(t, ok)
		svc.Charge(ctx, "claude-haiku-5-5", domain.Spend{Input: tokens})
	}

	first, second, third := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	spend(first, 9000)
	spend(second, 6000)

	status, err := svc.Status(context.Background(), second)
	require.NoError(t, err)
	require.True(t, status.Exhausted)
	require.Equal(t, 60, status.Percent)

	_, ok, err := svc.Begin(context.Background(), third)
	require.NoError(t, err)
	require.False(t, ok)

	_, err = svc.DeleteUserData(context.Background(), first)
	require.NoError(t, err)
	require.NoError(t, svc.ResetToday(context.Background(), second))
	_, ok, err = svc.Begin(context.Background(), third)
	require.NoError(t, err)
	require.False(t, ok, "deleting an account or resetting a budget must not refund the total")

	*now = now.Add(24 * time.Hour)
	_, ok, err = svc.Begin(context.Background(), third)
	require.NoError(t, err)
	require.True(t, ok)
}
