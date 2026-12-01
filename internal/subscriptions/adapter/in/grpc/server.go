package grpc

import (
	"context"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-billing/internal/subscriptions/usecase"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
)

type Billing interface {
	Entitlements(ctx context.Context, userID uuid.UUID) (usecase.Entitlements, error)
	DeleteUserData(ctx context.Context, userID uuid.UUID) (int64, error)
}

type Entitlements struct {
	billingv1.UnimplementedEntitlementServiceServer
	billing Billing
}

func NewEntitlements(billing Billing) *Entitlements {
	return &Entitlements{billing: billing}
}

func (s *Entitlements) GetEntitlements(ctx context.Context, req *billingv1.GetEntitlementsRequest) (*billingv1.GetEntitlementsResponse, error) {
	userID, err := parseUser(req.GetUserId())
	if err != nil {
		return nil, err
	}
	e, err := s.billing.Entitlements(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "read entitlements", "user_id", userID, "err", err)
		return nil, status.Error(codes.Internal, "read entitlements")
	}
	return &billingv1.GetEntitlementsResponse{Entitlements: &billingv1.Entitlements{
		Plan:         string(e.Plan),
		StorageBytes: e.Limits.StorageBytes,
		EditorDaily:  int32(e.Limits.EditorDaily),
		ChatDaily:    int32(e.Limits.ChatDaily),
	}}, nil
}

type UserData struct {
	billingv1.UnimplementedUserDataServiceServer
	billing Billing
}

func NewUserData(billing Billing) *UserData {
	return &UserData{billing: billing}
}

func (s *UserData) DeleteUserData(ctx context.Context, req *billingv1.DeleteUserDataRequest) (*billingv1.DeleteUserDataResponse, error) {
	userID, err := parseUser(req.GetUserId())
	if err != nil {
		return nil, err
	}
	n, err := s.billing.DeleteUserData(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "delete billing data", "user_id", userID, "err", err)
		return nil, status.Error(codes.Internal, "delete billing data")
	}
	return &billingv1.DeleteUserDataResponse{Records: n}, nil
}

func parseUser(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Error(codes.InvalidArgument, "user_id must be a uuid")
	}
	return id, nil
}
