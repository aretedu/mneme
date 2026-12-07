package billing

import (
	"context"
	"fmt"
	"time"
	"uuid"

	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
)

type Plans struct {
	client  billingv1.EntitlementServiceClient
	timeout time.Duration
}

func NewPlans(client billingv1.EntitlementServiceClient, timeout time.Duration) *Plans {
	return &Plans{client: client, timeout: timeout}
}

func (p *Plans) QuotaBytes(ctx context.Context, ownerID uuid.UUID) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	resp, err := p.client.GetEntitlements(ctx, &billingv1.GetEntitlementsRequest{UserId: ownerID.String()})
	if err != nil {
		return 0, fmt.Errorf("get entitlements: %w", err)
	}

	return resp.GetEntitlements().GetStorageBytes(), nil
}
