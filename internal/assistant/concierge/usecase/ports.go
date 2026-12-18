package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
)

type Repository interface {
	GetConversation(ctx context.Context, userID, id uuid.UUID) (domain.Conversation, error)
	InsertConversation(ctx context.Context, c domain.Conversation) error
	EmptyConversation(ctx context.Context, userID uuid.UUID) (domain.Conversation, error)
	CountConversations(ctx context.Context, userID uuid.UUID) (int, error)
	RenameConversation(ctx context.Context, userID, id uuid.UUID, title string) error
	TitleConversation(ctx context.Context, userID, id uuid.UUID, title string) error
	DeleteConversation(ctx context.Context, userID, id uuid.UUID) error
	UpdateConversation(ctx context.Context, c domain.Conversation) error
	InsertMessage(ctx context.Context, m domain.Message) error
	RecentMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]domain.Message, error)
	InsertClassification(ctx context.Context, c domain.Classification) error
	InsertReport(ctx context.Context, r domain.Report) error
	ListReports(ctx context.Context, status domain.ReportStatus, limit int) ([]domain.Report, error)
	UpdateReportStatus(ctx context.Context, id uuid.UUID, status domain.ReportStatus, at time.Time) error
	InsertPendingAction(ctx context.Context, a domain.PendingAction) error
	TakePendingAction(ctx context.Context, userID, id uuid.UUID) (domain.PendingAction, error)
	LivePendingAction(
		ctx context.Context, userID, conversationID uuid.UUID, now time.Time,
	) (domain.PendingAction, error)
	OpenReports(ctx context.Context, kind domain.ReportKind, since time.Time, limit int) ([]domain.Report, error)
	DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error)
	DeleteConversationsBefore(ctx context.Context, before time.Time) (int, error)
	UserConversations(ctx context.Context, userID uuid.UUID, limit int) ([]domain.ConversationSummary, error)
	UserMessages(
		ctx context.Context, userID uuid.UUID, conversationID *uuid.UUID, before time.Time, limit int,
	) ([]domain.LoggedMessage, error)
	UserReports(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Report, error)
}

type Turn struct {
	Role domain.Role
	Text string
}

type PendingInfo struct {
	Kind  domain.ActionKind
	Deck  string
	Cards int
}

type ClassifyInput struct {
	Text         string
	Previous     []Turn
	Page         domain.Page
	ClientErrors []domain.ClientError
	Pending      *PendingInfo
}

type DuplicateInput struct {
	Title      string
	Summary    string
	Candidates []domain.Report
}

type DuplicateMatch struct {
	Of   *uuid.UUID
	P    float64
	Same float64
}

type CallInput struct {
	Message   string
	Previous  []Turn
	Call      string
	Seen      []string
	Confirmed bool
	Fresh     bool
}

type RetryInput struct {
	Message string
	Failure string
}

type GateInput struct {
	Message  string
	Facts    []string
	Evidence []string
	Reply    string
}

type Classifier interface {
	Gate(ctx context.Context, in GateInput) (domain.GateVerdict, error)
	Call(ctx context.Context, in CallInput) (domain.CallVerdict, error)
	Retry(ctx context.Context, in RetryInput) (float64, error)
	Classify(ctx context.Context, in ClassifyInput) (domain.Scores, error)
	Duplicate(ctx context.Context, in DuplicateInput) (DuplicateMatch, error)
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
	ResultCancelled  ResultKind = "cancelled"
)

type FactKind string

const (
	FactCreatedDeck   FactKind = "created_deck"
	FactAddedCards    FactKind = "added_cards"
	FactUpdatedCards  FactKind = "updated_cards"
	FactDeletedCards  FactKind = "deleted_cards"
	FactDeletedDeck   FactKind = "deleted_deck"
	FactCreatedFolder FactKind = "created_folder"
	FactMovedDeck     FactKind = "moved_deck"
	FactSplitDeck     FactKind = "split_deck"
)

type Fact struct {
	Kind   FactKind
	Deck   string
	DeckID string
	Cards  int
	Folder string
	Parts  int
}

type ActInput struct {
	Text         string
	History      []Turn
	Page         domain.Page
	ClientErrors []domain.ClientError
	Hint         string
	Timezone     string
	Strong       bool
	Ask          domain.AskMode
}

type ActResult struct {
	Kind       ResultKind
	Facts      []Fact
	Reports    []Writeup
	Text       string
	Deck       string
	Pending    *domain.PendingAction
	Title      string
	Summary    string
	ToolErrors []string
	Evidence   []string
	Blocked    []string
	Stopped    string
}

type Writeup struct {
	Kind    domain.ReportKind
	Title   string
	Summary string
}

type RephraseInput struct {
	Message  string
	Facts    []string
	Evidence []string
	Reply    string
	Problem  string
}

type Actor interface {
	Act(ctx context.Context, userID uuid.UUID, in ActInput) (ActResult, error)
	Execute(ctx context.Context, userID uuid.UUID, a domain.PendingAction) (ActResult, error)
	Describe(ctx context.Context, kind domain.ReportKind, text string, history []Turn) (Writeup, error)
	Rephrase(ctx context.Context, in RephraseInput) (string, error)
}

type Notifier interface {
	Notify(ctx context.Context, r domain.Report) error
}

type Clock func() time.Time

type IDs func() uuid.UUID

type Budget interface {
	Begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error)
}
