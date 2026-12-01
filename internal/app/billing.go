package app

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
)

type plans struct {
	client  billingv1.EntitlementServiceClient
	timeout time.Duration
}

func (p plans) allowance(pick func(*billingv1.Entitlements) int32, fallback int) func(context.Context, uuid.UUID) int {
	return func(ctx context.Context, userID uuid.UUID) int {
		ctx, cancel := context.WithTimeout(ctx, p.timeout)
		defer cancel()
		resp, err := p.client.GetEntitlements(ctx, &billingv1.GetEntitlementsRequest{UserId: userID.String()})
		if err != nil {
			slog.WarnContext(ctx, "plan limits unavailable, using the default", "user_id", userID, "err", err)
			return fallback
		}
		return int(pick(resp.GetEntitlements()))
	}
}

func editorDaily(e *billingv1.Entitlements) int32 {
	return e.GetEditorDaily()
}

func chatDaily(e *billingv1.Entitlements) int32 {
	return e.GetChatDaily()
}
