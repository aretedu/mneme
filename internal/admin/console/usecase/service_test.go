package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

var (
	admin   = uuid.NewV7()
	user    = uuid.NewV7()
	errDown = errors.New("connection refused")
)

type users struct {
	usecase.Users

	mu      sync.Mutex
	actors  []string
	blocked string
	missing bool
}

func (u *users) remember(ctx context.Context) {
	actor := audit.ActorFrom(ctx)

	u.mu.Lock()
	defer u.mu.Unlock()

	u.actors = append(u.actors, string(actor.Type)+":"+actor.ID)
}

func (u *users) GetAccount(ctx context.Context, userID uuid.UUID) (usecase.Account, error) {
	u.remember(ctx)

	if u.missing {
		return usecase.Account{}, fmt.Errorf("%w: account", usecase.ErrNotFound)
	}

	return usecase.Account{ID: userID.String(), DisplayName: "Олена"}, nil
}

func (u *users) ListAccounts(ctx context.Context, _ string, _, _ int) (usecase.AccountList, error) {
	u.remember(ctx)

	return usecase.AccountList{Accounts: []usecase.Account{{ID: user.String()}}, Total: 1}, nil
}

func (u *users) BlockAccount(ctx context.Context, _ uuid.UUID, reason string) (usecase.Blocked, error) {
	u.remember(ctx)
	u.blocked = reason

	return usecase.Blocked{SessionsRevoked: 2}, nil
}

type cards struct {
	usecase.Cards
}

func (cards) LibrarySummary(context.Context, uuid.UUID) (usecase.LibrarySummary, error) {
	return usecase.LibrarySummary{Decks: 3}, nil
}

func (cards) RemoveDeck(context.Context, uuid.UUID, uuid.UUID) error {
	return fmt.Errorf("%w: deck", usecase.ErrNotFound)
}

type drive struct {
	usecase.Drive
}

func (drive) Storage(context.Context, uuid.UUID) (usecase.Storage, error) {
	return usecase.Storage{}, errDown
}

type billing struct {
	usecase.Billing
}

func (billing) Account(context.Context, uuid.UUID) (usecase.BillingAccount, error) {
	return usecase.BillingAccount{Plan: "plus"}, nil
}

func (billing) Plans(_ context.Context, ids []uuid.UUID) (usecase.Plans, error) {
	out := map[string]string{}
	for _, id := range ids {
		out[id.String()] = "pro"
	}

	return usecase.Plans{Plans: out}, nil
}

type assistant struct {
	usecase.Assistant
}

func (assistant) AIUsage(context.Context, uuid.UUID, int) (usecase.AIUsage, error) {
	return usecase.AIUsage{TodayMicros: 10}, nil
}

type events struct {
	list []usecase.Event
	err  error
}

func (e events) Events(_ context.Context, _ uuid.UUID, filter usecase.EventFilter) ([]usecase.Event, error) {
	if e.err != nil {
		return nil, e.err
	}

	var out []usecase.Event

	for _, ev := range e.list {
		if filter.Before.IsZero() || ev.At.Before(filter.Before) {
			out = append(out, ev)
		}
	}

	return out[:min(len(out), filter.Limit)], nil
}

type journal struct {
	mu       sync.Mutex
	begun    []usecase.JournalEntry
	finished map[uuid.UUID]error
	views    []string
}

func (j *journal) Begin(_ context.Context, e usecase.JournalEntry) (uuid.UUID, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.begun = append(j.begun, e)

	return uuid.NewV7(), nil
}

func (j *journal) Finish(_ context.Context, id uuid.UUID, failure error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.finished[id] = failure
}

func (j *journal) Actions(context.Context, uuid.UUID) ([]usecase.JournalEntry, error) {
	return j.begun, nil
}

func (j *journal) View(_ context.Context, _, _ uuid.UUID, section string) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.views = append(j.views, section)
}

func (j *journal) Views(context.Context, uuid.UUID) ([]usecase.JournalView, error) {
	return nil, nil
}

func event(service, id string, at time.Time) usecase.Event {
	return usecase.Event{ID: id, Service: service, Kind: "x", At: at}
}

func setup(t *testing.T) (*usecase.Service, *users, *journal) {
	t.Helper()

	u := &users{}
	j := &journal{finished: map[uuid.UUID]error{}}
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	svc := usecase.NewService(usecase.Sources{
		Users: u, Cards: cards{}, Drive: drive{}, Billing: billing{}, Assistant: assistant{},
		Events: map[string]usecase.Events{
			usecase.ServiceUsers: events{list: []usecase.Event{
				event("users", "0190a000-0000-7000-8000-000000000003", t0.Add(3*time.Minute)),
				event("users", "0190a000-0000-7000-8000-000000000001", t0.Add(time.Minute)),
			}},
			usecase.ServiceCards: events{list: []usecase.Event{
				event("cards", "0190a000-0000-7000-8000-000000000004", t0.Add(4*time.Minute)),
				event("cards", "0190a000-0000-7000-8000-000000000002", t0.Add(2*time.Minute)),
			}},
			usecase.ServiceDrive:     events{err: errDown},
			usecase.ServiceBilling:   events{},
			usecase.ServiceAssistant: events{},
		},
	}, j)

	return svc, u, j
}

func TestOverviewMarksDownServicesUnavailable(t *testing.T) {
	svc, u, j := setup(t)

	res, err := svc.Overview(context.Background(), admin, user)
	require.NoError(t, err)
	assert.Equal(t, []string{usecase.ServiceDrive}, res.Unavailable)
	assert.Equal(t, "Олена", res.Get("account").(usecase.Account).DisplayName)
	assert.EqualValues(t, 3, res.Get("library").(usecase.LibrarySummary).Decks)
	assert.Nil(t, res.Get("storage"))
	assert.Equal(t, []string{"overview"}, j.views)
	assert.Equal(t, []string{"admin:" + admin.String()}, u.actors)
}

func TestOverviewOfMissingUserIsNotFound(t *testing.T) {
	svc, u, _ := setup(t)
	u.missing = true

	_, err := svc.Overview(context.Background(), admin, user)
	require.ErrorIs(t, err, usecase.ErrNotFound)
}

func TestUsersCarryTheirPlans(t *testing.T) {
	svc, _, _ := setup(t)

	res, err := svc.Users(context.Background(), admin, usecase.Page{Query: "олена"})
	require.NoError(t, err)
	assert.Equal(t, "pro", res.Get("plans").(usecase.Plans).Plans[user.String()])
}

func TestEventsMergeAcrossServicesNewestFirst(t *testing.T) {
	svc, _, _ := setup(t)

	page, err := svc.Events(context.Background(), admin, user, usecase.EventQuery{Limit: 3})
	require.NoError(t, err)
	require.Len(t, page.Events, 3)
	assert.Equal(t, []string{"cards", "users", "cards"},
		[]string{page.Events[0].Service, page.Events[1].Service, page.Events[2].Service})
	assert.Equal(t, []string{usecase.ServiceDrive}, page.Unavailable)
	require.NotNil(t, page.Next)

	rest, err := svc.Events(context.Background(), admin, user, usecase.EventQuery{
		Before: page.Next.Before, BeforeID: page.Next.BeforeID, Limit: 3,
	})
	require.NoError(t, err)
	require.Len(t, rest.Events, 1)
	assert.Nil(t, rest.Next)

	_, err = svc.Events(context.Background(), admin, user, usecase.EventQuery{Services: []string{"mail"}})
	require.ErrorIs(t, err, usecase.ErrInvalid)
}

func TestActionsAreJournaledWithReason(t *testing.T) {
	svc, u, j := setup(t)

	res, err := svc.Act(context.Background(), admin, user, usecase.ActionInput{
		Action: usecase.ActionBlock, Reason: "  розсилає   спам ",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 2, res.Response.(usecase.Blocked).SessionsRevoked)
	assert.Equal(t, "розсилає спам", u.blocked)
	require.Len(t, j.begun, 1)
	assert.Equal(t, "Олена", j.begun[0].TargetName)
	require.Contains(t, j.finished, res.JournalID)
	assert.NoError(t, j.finished[res.JournalID])
}

func TestFailedActionIsJournaledAsFailed(t *testing.T) {
	svc, _, j := setup(t)

	_, err := svc.Act(context.Background(), admin, user, usecase.ActionInput{
		Action: usecase.ActionDeleteDeck, Reason: "порушення правил", DeckID: uuid.NewV7().String(),
	})
	require.ErrorIs(t, err, usecase.ErrNotFound)
	require.Len(t, j.finished, 1)

	for _, failure := range j.finished {
		assert.Error(t, failure)
	}
}

func TestActionValidation(t *testing.T) {
	svc, _, j := setup(t)
	future := time.Now().Add(24 * time.Hour)

	for name, in := range map[string]usecase.ActionInput{
		"no reason":          {Action: usecase.ActionUnblock, Reason: " "},
		"unknown action":     {Action: "promote", Reason: "причина"},
		"block self":         {Action: usecase.ActionBlock, Reason: "причина"},
		"delete unconfirmed": {Action: usecase.ActionDeleteAccount, Reason: "причина", Confirm: "так"},
		"bad token":          {Action: usecase.ActionRevokeToken, Reason: "причина", TokenID: "abc"},
		"free plan":          {Action: usecase.ActionGrantPlan, Reason: "причина", Plan: "free", Until: future},
		"past grant":         {Action: usecase.ActionGrantPlan, Reason: "причина", Plan: "pro", Until: time.Now().Add(-time.Hour)},
		"zero quota":         {Action: usecase.ActionSetQuota, Reason: "причина"},
	} {
		t.Run(name, func(t *testing.T) {
			target := user
			if name == "block self" {
				target = admin
			}

			_, err := svc.Act(context.Background(), admin, target, in)
			require.ErrorIs(t, err, usecase.ErrInvalid)
		})
	}

	assert.Empty(t, j.begun)
}
