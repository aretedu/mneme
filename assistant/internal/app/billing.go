package app

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
)

type plans struct {
	client   billingv1.EntitlementServiceClient
	timeout  time.Duration
	fallback int64
}

func (p plans) aiDailyMicros(ctx context.Context, userID uuid.UUID) int64 {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	resp, err := p.client.GetEntitlements(ctx, &billingv1.GetEntitlementsRequest{UserId: userID.String()})
	if err != nil {
		slog.WarnContext(ctx, "plan limits unavailable, using the default", "user_id", userID, "err", err)
		return p.fallback
	}

	if budget := resp.GetEntitlements().GetAiDailyMicros(); budget > 0 {
		return budget
	}

	return p.fallback
}
