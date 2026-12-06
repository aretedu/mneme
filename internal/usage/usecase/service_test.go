package usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-ai"

	"github.com/aretedu/mneme-assistant/internal/usage/adapter/meter"
	"github.com/aretedu/mneme-assistant/internal/usage/domain"
	"github.com/aretedu/mneme-assistant/internal/usage/usecase"
)

type key struct {
	user uuid.UUID
	day  time.Time
}

type memRepo struct {
	mu    sync.Mutex
	spent map[key]int64
	fail  error
}

func (m *memRepo) Add(_ context.Context, userID uuid.UUID, day time.Time, micros int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	m.spent[key{userID, day}] += micros
	return nil
}

func (m *memRepo) Spent(_ context.Context, userID uuid.UUID, day time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.spent[key{userID, day}], m.fail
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

type fakeAgent struct{ out ai.Outcome }

func (f fakeAgent) Run(context.Context, ai.Task) (ai.Outcome, error) { return f.out, nil }

type fakeClassifier struct{ v ai.Verdict }

func (f fakeClassifier) Classify(context.Context, ai.Classification) (ai.Verdict, error) {
	return f.v, nil
}

type fakeGenerator struct {
	out ai.Generated
	err error
}

func (f fakeGenerator) Generate(context.Context, ai.Prompt) (ai.Generated, error) { return f.out, f.err }

func setup(t *testing.T, budget int64) (*usecase.Service, *memRepo, *time.Time) {
	t.Helper()
	prices, err := domain.ParsePrices("claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10,jev=0.042/0", "2/10")
	require.NoError(t, err)
	repo := &memRepo{spent: map[key]int64{}}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	svc := usecase.NewService(repo, prices, func(context.Context, uuid.UUID) int64 { return budget }, func() time.Time { return now })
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
	meter.Generator(fakeGenerator{out: ai.Generated{Usage: ai.Usage{InputTokens: 1000, OutputTokens: 100}}}, svc, "claude-opus-5-5").Generate(ctx, ai.Prompt{})
	require.Equal(t, int64(6000), repo.spent[key{user, domain.Day(*now)}])
}

func TestFailedCallsStillPayForTheirTokens(t *testing.T) {
	svc, repo, now := setup(t, 10000)
	user := uuid.NewV7()
	ctx, _, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)

	_, err = meter.Generator(fakeGenerator{out: ai.Generated{Model: "claude-haiku-5-5", Usage: ai.Usage{InputTokens: 1000}}, err: ai.ErrRefused}, svc, "claude-haiku-5-5").Generate(ctx, ai.Prompt{})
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
	svc.Charge(ctx, "claude-haiku-5-5", 5000, 0)
	_, ok, err := svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.False(t, ok)

	*now = now.Add(24 * time.Hour)
	_, ok, err = svc.Begin(context.Background(), user)
	require.NoError(t, err)
	require.True(t, ok)

	*now = now.Add(40 * 24 * time.Hour)
	n, err := svc.Cleanup(context.Background(), 35*24*time.Hour)
	require.NoError(t, err)
	require.Equal(t, 1, n)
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
	svc.Charge(ctx, "jev", 3000, 0)
	n, err := svc.DeleteUserData(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, 1, n)
}
