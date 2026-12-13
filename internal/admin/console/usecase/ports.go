package usecase

import (
	"context"
	"time"
	"uuid"
)

const (
	ServiceUsers     = "users"
	ServiceCards     = "cards"
	ServiceDrive     = "drive"
	ServiceBilling   = "billing"
	ServiceAssistant = "assistant"
)

var Services = []string{ServiceUsers, ServiceCards, ServiceDrive, ServiceBilling, ServiceAssistant}

type Users interface {
	ListAccounts(ctx context.Context, query string, limit, offset int) (AccountList, error)
	GetAccount(ctx context.Context, userID uuid.UUID) (Account, error)
	ListSessions(ctx context.Context, userID uuid.UUID) (Sessions, error)
	ListAgentTokens(ctx context.Context, userID uuid.UUID) (AgentTokens, error)
	BlockAccount(ctx context.Context, userID uuid.UUID, reason string) (Blocked, error)
	UnblockAccount(ctx context.Context, userID uuid.UUID) error
	RevokeSession(ctx context.Context, userID uuid.UUID, sessionID string) error
	RevokeAllSessions(ctx context.Context, userID uuid.UUID) (Revoked, error)
	RevokeAgentToken(ctx context.Context, userID, tokenID uuid.UUID) error
	DeleteAccount(ctx context.Context, userID uuid.UUID) error
}

type Cards interface {
	LibrarySummary(ctx context.Context, userID uuid.UUID) (LibrarySummary, error)
	Folders(ctx context.Context, userID uuid.UUID) (Folders, error)
	Decks(ctx context.Context, userID uuid.UUID) (Decks, error)
	DeckCards(ctx context.Context, userID, deckID uuid.UUID) (DeckCards, error)
	ReviewLog(ctx context.Context, userID uuid.UUID, before time.Time, limit int) (ReviewLog, error)
	UnpublishDeck(ctx context.Context, userID, deckID uuid.UUID) error
	RemoveDeck(ctx context.Context, userID, deckID uuid.UUID) error
}

type Drive interface {
	Storage(ctx context.Context, userID uuid.UUID) (Storage, error)
	Files(ctx context.Context, userID uuid.UUID, limit, offset int) (StoredFiles, error)
	SetQuotaOverride(ctx context.Context, userID uuid.UUID, quota *int64) error
	DeleteFile(ctx context.Context, userID, fileID uuid.UUID) error
}

type Billing interface {
	Account(ctx context.Context, userID uuid.UUID) (BillingAccount, error)
	Plans(ctx context.Context, userIDs []uuid.UUID) (Plans, error)
	GrantPlan(ctx context.Context, userID uuid.UUID, plan string, until time.Time) error
	CancelSubscription(ctx context.Context, userID uuid.UUID) error
	EndSubscriptionNow(ctx context.Context, userID uuid.UUID) error
}

type Assistant interface {
	AIUsage(ctx context.Context, userID uuid.UUID, days int) (AIUsage, error)
	AICalls(ctx context.Context, userID uuid.UUID, before time.Time, limit int) (AICalls, error)
	Conversations(ctx context.Context, userID uuid.UUID) (Conversations, error)
	ChatMessages(
		ctx context.Context, userID uuid.UUID, conversation *uuid.UUID, before time.Time, limit int,
	) (ChatMessages, error)
	Reports(ctx context.Context, userID uuid.UUID) (Reports, error)
	ResetAIBudget(ctx context.Context, userID uuid.UUID) error
}

type EventFilter struct {
	Before   time.Time
	BeforeID string
	Kinds    []string
	Limit    int
}

type Events interface {
	Events(ctx context.Context, userID uuid.UUID, filter EventFilter) ([]Event, error)
}

type Sources struct {
	Users     Users
	Cards     Cards
	Drive     Drive
	Billing   Billing
	Assistant Assistant
	Events    map[string]Events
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
