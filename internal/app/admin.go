package app

import (
	"context"
	"errors"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
	"github.com/aretedu/mneme-billing/internal/subscriptions/usecase"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
)

const (
	adminHistory   = 50
	maxBatchLookup = 500
)

type adminServer struct {
	billingv1.UnimplementedAdminServiceServer

	billing *usecase.Service
}

func (s adminServer) GetBillingAccount(
	ctx context.Context, req *billingv1.GetBillingAccountRequest,
) (*billingv1.GetBillingAccountResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	overview, err := s.billing.Overview(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	payments, err := s.billing.Payments(ctx, userID, adminHistory)
	if err != nil {
		return nil, adminError(err)
	}

	checkouts, err := s.billing.Checkouts(ctx, userID, adminHistory)
	if err != nil {
		return nil, adminError(err)
	}

	resp := &billingv1.GetBillingAccountResponse{
		Plan: string(overview.Entitlements.Plan),
		Entitlements: &billingv1.Entitlements{
			Plan:          string(overview.Entitlements.Plan),
			StorageBytes:  overview.Entitlements.Limits.StorageBytes,
			AiDailyMicros: overview.Entitlements.Limits.AIDailyMicros,
		},
		Payments:  make([]*billingv1.Payment, 0, len(payments)),
		Checkouts: make([]*billingv1.Checkout, 0, len(checkouts)),
	}

	if sub := overview.Subscription; sub != nil {
		resp.Subscription = &billingv1.Subscription{
			Plan:              string(sub.Plan),
			Period:            string(sub.Period),
			Status:            string(sub.Status),
			PeriodStart:       timestamppb.New(sub.PeriodStart),
			PeriodEnd:         timestamppb.New(sub.PeriodEnd),
			CancelAtPeriodEnd: sub.CancelAtPeriodEnd,
			NextPlan:          string(sub.NextPlan),
			NextPeriod:        string(sub.NextPeriod),
			Retries:           int32(sub.Retries),
			CreatedAt:         timestamppb.New(sub.CreatedAt),
		}
	}

	if overview.Method != nil {
		resp.PaymentMethod = overview.Method.Label
	}

	for _, p := range payments {
		resp.Payments = append(resp.Payments, &billingv1.Payment{
			Id:        p.ID.String(),
			Kind:      string(p.Kind),
			Plan:      string(p.Plan),
			Period:    string(p.Period),
			Amount:    p.Amount.Amount,
			Currency:  p.Amount.Currency,
			Status:    string(p.Status),
			Provider:  p.Provider,
			Failure:   p.Failure,
			CreatedAt: timestamppb.New(p.CreatedAt),
			SettledAt: optionalTime(p.SettledAt),
		})
	}

	for _, c := range checkouts {
		resp.Checkouts = append(resp.Checkouts, &billingv1.Checkout{
			Id:          c.ID.String(),
			Plan:        string(c.Plan),
			Period:      string(c.Period),
			Amount:      c.Amount.Amount,
			Currency:    c.Amount.Currency,
			Status:      string(c.Status),
			Failure:     c.Failure,
			CreatedAt:   timestamppb.New(c.CreatedAt),
			CompletedAt: optionalTime(c.CompletedAt),
		})
	}

	return resp, nil
}

func (s adminServer) BatchGetPlans(
	ctx context.Context, req *billingv1.BatchGetPlansRequest,
) (*billingv1.BatchGetPlansResponse, error) {
	if len(req.GetUserIds()) > maxBatchLookup {
		return nil, status.Errorf(codes.InvalidArgument, "at most %d user ids", maxBatchLookup)
	}

	ids := make([]uuid.UUID, 0, len(req.GetUserIds()))

	for _, raw := range req.GetUserIds() {
		id, err := parseUserID(raw)
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	plans, err := s.billing.Plans(ctx, ids)
	if err != nil {
		return nil, adminError(err)
	}

	out := make(map[string]string, len(plans))
	for id, plan := range plans {
		out[id.String()] = string(plan)
	}

	return &billingv1.BatchGetPlansResponse{Plans: out}, nil
}

func (s adminServer) GrantPlan(
	ctx context.Context, req *billingv1.GrantPlanRequest,
) (*billingv1.GrantPlanResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	plan, err := domain.ParsePlan(req.GetPlan())
	if err != nil {
		return nil, adminError(err)
	}

	if req.GetUntil() == nil {
		return nil, status.Error(codes.InvalidArgument, "until is required")
	}

	if err := s.billing.GrantPlan(ctx, userID, plan, req.GetUntil().AsTime()); err != nil {
		return nil, adminError(err)
	}

	return &billingv1.GrantPlanResponse{}, nil
}

func (s adminServer) CancelSubscription(
	ctx context.Context, req *billingv1.CancelSubscriptionRequest,
) (*billingv1.CancelSubscriptionResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.billing.Cancel(ctx, userID); err != nil {
		return nil, adminError(err)
	}

	return &billingv1.CancelSubscriptionResponse{}, nil
}

func (s adminServer) EndSubscriptionNow(
	ctx context.Context, req *billingv1.EndSubscriptionNowRequest,
) (*billingv1.EndSubscriptionNowResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.billing.EndPeriodNow(ctx, userID); err != nil {
		return nil, adminError(err)
	}

	return &billingv1.EndSubscriptionNowResponse{}, nil
}

func parseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", raw)
	}

	return id, nil
}

func adminError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrNoSubscription), errors.Is(err, domain.ErrNotCancelled):
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	return err
}

func optionalTime(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}

	return timestamppb.New(*t)
}
