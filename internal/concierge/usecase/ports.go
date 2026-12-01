package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
)

type Repository interface {
	LatestConversation(ctx context.Context, userID uuid.UUID, since time.Time) (domain.Conversation, error)
	GetConversation(ctx context.Context, userID, id uuid.UUID) (domain.Conversation, error)
	InsertConversation(ctx context.Context, c domain.Conversation) error
	UpdateConversation(ctx context.Context, c domain.Conversation) error
	InsertMessage(ctx context.Context, m domain.Message) error
	RecentMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]domain.Message, error)
	CountUserMessagesSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error)
	InsertClassification(ctx context.Context, c domain.Classification) error
	InsertReport(ctx context.Context, r domain.Report) error
	ListReports(ctx context.Context, status domain.ReportStatus, limit int) ([]domain.Report, error)
	UpdateReportStatus(ctx context.Context, id uuid.UUID, status domain.ReportStatus, at time.Time) error
	InsertPendingAction(ctx context.Context, a domain.PendingAction) error
	TakePendingAction(ctx context.Context, userID, id uuid.UUID) (domain.PendingAction, error)
	DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error)
	DeleteConversationsBefore(ctx context.Context, before time.Time) (int, error)
}

type Turn struct {
	Role domain.Role
	Text string
}

type ClassifyInput struct {
	Text         string
	Previous     []Turn
	Page         domain.Page
	ClientErrors []domain.ClientError
}

type Classifier interface {
	Classify(ctx context.Context, in ClassifyInput) (domain.Scores, error)
}

type ResultKind string

const (
	ResultDone       ResultKind = "done"
	ResultQuestion   ResultKind = "question"
	ResultConfirm    ResultKind = "confirm"
	ResultLocked     ResultKind = "locked"
	ResultEscalate   ResultKind = "escalate"
	ResultRefused    ResultKind = "refused"
	ResultFailed     ResultKind = "failed"
	ResultNoProgress ResultKind = "no_progress"
)

type FactKind string

const (
	FactCreatedDeck  FactKind = "created_deck"
	FactAddedCards   FactKind = "added_cards"
	FactUpdatedCards FactKind = "updated_cards"
	FactDeletedCards FactKind = "deleted_cards"
	FactDeletedDeck  FactKind = "deleted_deck"
)

type Fact struct {
	Kind  FactKind
	Deck  string
	Cards int
}

type ActInput struct {
	Route   domain.Route
	Text    string
	History []Turn
	Page    domain.Page
}

type ActResult struct {
	Kind       ResultKind
	Facts      []Fact
	Text       string
	Deck       string
	Pending    *domain.PendingAction
	Title      string
	Summary    string
	ToolErrors []string
}

type Writeup struct {
	Title   string
	Summary string
}

type Actor interface {
	Act(ctx context.Context, userID uuid.UUID, in ActInput) (ActResult, error)
	Execute(ctx context.Context, userID uuid.UUID, a domain.PendingAction) (ActResult, error)
	Describe(ctx context.Context, kind domain.ReportKind, text string, history []Turn) (Writeup, error)
}

type Notifier interface {
	Notify(ctx context.Context, r domain.Report) error
}

type Clock func() time.Time

type IDs func() uuid.UUID

type Allowance func(ctx context.Context, userID uuid.UUID) int
