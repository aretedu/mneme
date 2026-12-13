package usecase_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aretedu/mneme-admin/internal/console/usecase"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	"github.com/aretedu/mneme-kit/audit"
)

var (
	admin = uuid.NewV7()
	user  = uuid.NewV7()
	down  = status.Error(codes.Unavailable, "connection refused")
)

type users struct {
	usersv1.AdminServiceClient

	mu      sync.Mutex
	actors  []string
	blocked string
	missing bool
}

func (u *users) remember(ctx context.Context) {
	md, _ := metadata.FromOutgoingContext(ctx)

	u.mu.Lock()
	defer u.mu.Unlock()

	u.actors = append(u.actors, md.Get(audit.ActorMetadataKey)...)
}

func (u *users) GetAccount(
	ctx context.Context, req *usersv1.GetAccountRequest, _ ...grpc.CallOption,
) (*usersv1.GetAccountResponse, error) {
	u.remember(ctx)

	if u.missing {
		return nil, status.Error(codes.NotFound, "account not found")
	}

	return &usersv1.GetAccountResponse{Account: &usersv1.Account{Id: req.GetUserId(), DisplayName: "Олена"}}, nil
}

func (u *users) ListAccounts(
	ctx context.Context, _ *usersv1.ListAccountsRequest, _ ...grpc.CallOption,
) (*usersv1.ListAccountsResponse, error) {
	u.remember(ctx)

	return &usersv1.ListAccountsResponse{Accounts: []*usersv1.Account{{Id: user.String()}}, Total: 1}, nil
}

func (u *users) BlockAccount(
	ctx context.Context, req *usersv1.BlockAccountRequest, _ ...grpc.CallOption,
) (*usersv1.BlockAccountResponse, error) {
	u.remember(ctx)
	u.blocked = req.GetReason()

	return &usersv1.BlockAccountResponse{SessionsRevoked: 2}, nil
}

type cards struct {
	cardsv1.AdminServiceClient
}

func (cards) GetLibrarySummary(
	context.Context, *cardsv1.GetLibrarySummaryRequest, ...grpc.CallOption,
) (*cardsv1.GetLibrarySummaryResponse, error) {
	return &cardsv1.GetLibrarySummaryResponse{Decks: 3}, nil
}

func (cards) RemoveDeck(context.Context, *cardsv1.RemoveDeckRequest, ...grpc.CallOption) (*cardsv1.RemoveDeckResponse, error) {
	return nil, status.Error(codes.NotFound, "deck not found")
}

type drive struct {
	drivev1.AdminServiceClient
}

func (drive) GetStorage(context.Context, *drivev1.GetStorageRequest, ...grpc.CallOption) (*drivev1.GetStorageResponse, error) {
	return nil, down
}

type billing struct {
	billingv1.AdminServiceClient
}

func (billing) GetBillingAccount(
	context.Context, *billingv1.GetBillingAccountRequest, ...grpc.CallOption,
) (*billingv1.GetBillingAccountResponse, error) {
	return &billingv1.GetBillingAccountResponse{Plan: "plus"}, nil
}

func (billing) BatchGetPlans(
	_ context.Context, req *billingv1.BatchGetPlansRequest, _ ...grpc.CallOption,
) (*billingv1.BatchGetPlansResponse, error) {
	out := map[string]string{}
	for _, id := range req.GetUserIds() {
		out[id] = "pro"
	}

	return &billingv1.BatchGetPlansResponse{Plans: out}, nil
}

type assistant struct {
	assistantv1.AdminServiceClient
}

func (assistant) GetAiUsage(context.Context, *assistantv1.GetAiUsageRequest, ...grpc.CallOption) (*assistantv1.GetAiUsageResponse, error) {
	return &assistantv1.GetAiUsageResponse{TodayMicros: 10}, nil
}

type events struct {
	list []*auditv1.Event
	err  error
}

func (e events) ListEvents(
	_ context.Context, req *auditv1.ListEventsRequest, _ ...grpc.CallOption,
) (*auditv1.ListEventsResponse, error) {
	if e.err != nil {
		return nil, e.err
	}

	var out []*auditv1.Event

	for _, ev := range e.list {
		if req.GetBefore() == nil || ev.GetAt().AsTime().Before(req.GetBefore().AsTime()) {
			out = append(out, ev)
		}
	}

	return &auditv1.ListEventsResponse{Events: out[:min(len(out), int(req.GetLimit()))]}, nil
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

func event(service, id string, at time.Time) *auditv1.Event {
	return &auditv1.Event{Id: id, Service: service, Kind: "x", At: timestamppb.New(at)}
}

func setup(t *testing.T) (*usecase.Service, *users, *journal) {
	t.Helper()

	u := &users{}
	j := &journal{finished: map[uuid.UUID]error{}}
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	svc := usecase.NewService(usecase.Clients{
		Users: u, Cards: cards{}, Drive: drive{}, Billing: billing{}, Assistant: assistant{},
		Audit: map[string]auditv1.AuditServiceClient{
			usecase.ServiceUsers: events{list: []*auditv1.Event{
				event("users", "0190a000-0000-7000-8000-000000000003", t0.Add(3*time.Minute)),
				event("users", "0190a000-0000-7000-8000-000000000001", t0.Add(time.Minute)),
			}},
			usecase.ServiceCards: events{list: []*auditv1.Event{
				event("cards", "0190a000-0000-7000-8000-000000000004", t0.Add(4*time.Minute)),
				event("cards", "0190a000-0000-7000-8000-000000000002", t0.Add(2*time.Minute)),
			}},
			usecase.ServiceDrive:     events{err: down},
			usecase.ServiceBilling:   events{},
			usecase.ServiceAssistant: events{},
		},
	}, j, usecase.Settings{Timeouts: map[string]time.Duration{usecase.ServiceUsers: time.Second}})

	return svc, u, j
}

func TestOverviewMarksDownServicesUnavailable(t *testing.T) {
	svc, u, j := setup(t)

	res, err := svc.Overview(context.Background(), admin, user)
	require.NoError(t, err)
	assert.Equal(t, []string{usecase.ServiceDrive}, res.Unavailable)
	assert.Equal(t, "Олена", res.Get("account").(*usersv1.Account).GetDisplayName())
	assert.EqualValues(t, 3, res.Get("library").(*cardsv1.GetLibrarySummaryResponse).GetDecks())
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
	assert.Equal(t, "pro", res.Get("plans").(*billingv1.BatchGetPlansResponse).GetPlans()[user.String()])
}

func TestEventsMergeAcrossServicesNewestFirst(t *testing.T) {
	svc, _, _ := setup(t)

	page, err := svc.Events(context.Background(), admin, user, usecase.EventQuery{Limit: 3})
	require.NoError(t, err)
	require.Len(t, page.Events, 3)
	assert.Equal(t, []string{"cards", "users", "cards"},
		[]string{page.Events[0].GetService(), page.Events[1].GetService(), page.Events[2].GetService()})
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
	assert.EqualValues(t, 2, res.Response.(*usersv1.BlockAccountResponse).GetSessionsRevoked())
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
