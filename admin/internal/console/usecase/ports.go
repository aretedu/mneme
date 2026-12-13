package usecase

import (
	"context"
	"time"
	"uuid"

	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
)

const (
	ServiceUsers     = "users"
	ServiceCards     = "cards"
	ServiceDrive     = "drive"
	ServiceBilling   = "billing"
	ServiceAssistant = "assistant"
)

var Services = []string{ServiceUsers, ServiceCards, ServiceDrive, ServiceBilling, ServiceAssistant}

type Clients struct {
	Users     usersv1.AdminServiceClient
	Cards     cardsv1.AdminServiceClient
	Drive     drivev1.AdminServiceClient
	Billing   billingv1.AdminServiceClient
	Assistant assistantv1.AdminServiceClient
	Audit     map[string]auditv1.AuditServiceClient
}

type JournalEntry struct {
	ID         uuid.UUID
	AdminID    uuid.UUID
	Target     uuid.UUID
	TargetName string
	Action     string
	Reason     string
	Payload    map[string]any
	Outcome    string
	Error      string
	At         time.Time
	FinishedAt *time.Time
}

type JournalView struct {
	AdminID uuid.UUID
	Section string
	At      time.Time
}

type Journal interface {
	Begin(ctx context.Context, entry JournalEntry) (uuid.UUID, error)
	Finish(ctx context.Context, id uuid.UUID, failure error)
	Actions(ctx context.Context, target uuid.UUID) ([]JournalEntry, error)
	View(ctx context.Context, adminID, target uuid.UUID, section string)
	Views(ctx context.Context, target uuid.UUID) ([]JournalView, error)
}
