package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func conversation(c dbgen.ConciergeConversation) domain.Conversation {
	return domain.Conversation{
		ID: c.ID, UserID: c.UserID, Title: c.Title, Awaiting: domain.Awaiting(c.Awaiting),
		PendingText: c.PendingText, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func notFound(err error, what string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	return fmt.Errorf("%s: %w", what, err)
}

func (r *Repository) GetConversation(ctx context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	c, err := r.queries.GetConversation(ctx, dbgen.GetConversationParams{ID: id, UserID: userID})
	if err != nil {
		return domain.Conversation{}, notFound(err, "select conversation")
	}

	return conversation(c), nil
}

func (r *Repository) InsertConversation(ctx context.Context, c domain.Conversation) error {
	err := r.queries.InsertConversation(ctx, dbgen.InsertConversationParams{
		ID: c.ID, UserID: c.UserID, Title: c.Title, Awaiting: string(c.Awaiting), PendingText: c.PendingText,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert conversation: %w", err)
	}

	return nil
}

func (r *Repository) EmptyConversation(ctx context.Context, userID uuid.UUID) (domain.Conversation, error) {
	c, err := r.queries.EmptyConversation(ctx, userID)
	if err != nil {
		return domain.Conversation{}, notFound(err, "select empty conversation")
	}

	return conversation(c), nil
}

func (r *Repository) CountConversations(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.CountConversations(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count conversations: %w", err)
	}

	return int(n), nil
}

func (r *Repository) RenameConversation(ctx context.Context, userID, id uuid.UUID, title string) error {
	n, err := r.queries.RenameConversation(ctx, dbgen.RenameConversationParams{ID: id, UserID: userID, Title: title})
	if err != nil {
		return fmt.Errorf("rename conversation: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) TitleConversation(ctx context.Context, userID, id uuid.UUID, title string) error {
	err := r.queries.TitleConversation(ctx, dbgen.TitleConversationParams{ID: id, UserID: userID, Title: title})
	if err != nil {
		return fmt.Errorf("title conversation: %w", err)
	}

	return nil
}

func (r *Repository) DeleteConversation(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeleteConversation(ctx, dbgen.DeleteConversationParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) UpdateConversation(ctx context.Context, c domain.Conversation) error {
	n, err := r.queries.UpdateConversation(ctx, dbgen.UpdateConversationParams{
		ID: c.ID, UserID: c.UserID, Awaiting: string(c.Awaiting), PendingText: c.PendingText, UpdatedAt: c.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update conversation: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) InsertMessage(ctx context.Context, m domain.Message) error {
	err := r.queries.InsertMessage(ctx, dbgen.InsertMessageParams{
		ID: m.ID, ConversationID: m.ConversationID, UserID: m.UserID, Role: string(m.Role), Text: m.Text,
		CreatedAt: m.CreatedAt, Actions: m.Actions,
	})
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	return nil
}

func (r *Repository) RecentMessages(
	ctx context.Context, conversationID uuid.UUID, limit int,
) ([]domain.Message, error) {
	rows, err := r.queries.RecentMessages(ctx, dbgen.RecentMessagesParams{
		ConversationID: conversationID,
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("select messages: %w", err)
	}

	out := make([]domain.Message, 0, len(rows))
	for _, m := range rows {
		out = append(out, domain.Message{
			ID: m.ID, ConversationID: m.ConversationID, UserID: m.UserID,
			Role: domain.Role(m.Role), Text: m.Text, CreatedAt: m.CreatedAt, Actions: m.Actions,
		})
	}

	return out, nil
}

type storedSignals struct {
	AsksAction float64                   `json:"asksAction"`
	AsksHow    float64                   `json:"asksHow"`
	Broken     float64                   `json:"broken"`
	Social     float64                   `json:"social"`
	SocialKind domain.Social             `json:"socialKind,omitempty"`
	Injection  float64                   `json:"injection"`
	Severity   float64                   `json:"severity"`
	Confirm    map[domain.Answer]float64 `json:"confirm,omitempty"`
	Flagged    bool                      `json:"flagged,omitempty"`
	Unhappy    float64                   `json:"unhappy,omitempty"`
}

type storedScores struct {
	Route map[domain.Route]float64 `json:"route"`
	Tone  map[domain.Tone]float64  `json:"tone"`
}

func (r *Repository) InsertClassification(ctx context.Context, c domain.Classification) error {
	scores, err := json.Marshal(storedScores{Route: c.Scores.Route, Tone: c.Scores.ToneProbs})
	if err != nil {
		return fmt.Errorf("encode scores: %w", err)
	}

	signals, err := json.Marshal(storedSignals{
		AsksAction: c.Scores.AsksAction, AsksHow: c.Scores.AsksHow, Broken: c.Scores.Broken,
		Social: c.Scores.Social, SocialKind: c.Scores.SocialKind, Injection: c.Scores.Injection,
		Severity: c.Scores.Severity, Unhappy: c.Scores.Unhappy, Confirm: c.Scores.Confirm,
		Flagged: c.Decision.Injection,
	})
	if err != nil {
		return fmt.Errorf("encode signals: %w", err)
	}

	err = r.queries.InsertClassification(ctx, dbgen.InsertClassificationParams{
		MessageID: c.MessageID, UserID: c.UserID, Classifier: c.Scores.Classifier, Model: c.Scores.Model,
		Scores: scores,
		Tone:   string(c.Scores.Tone), AboutMneme: c.Scores.AboutMneme, HasTarget: c.Scores.HasTarget,
		Route: string(c.Decision.Route), Clarify: string(c.Decision.Clarify), Uncertain: c.Decision.Uncertain,
		Reason:    c.Decision.Reason,
		LatencyMs: int32(c.Scores.Latency.Milliseconds()), CreatedAt: c.CreatedAt, Signals: signals,
	})
	if err != nil {
		return fmt.Errorf("insert classification: %w", err)
	}

	return nil
}

func (r *Repository) InsertReport(ctx context.Context, rep domain.Report) error {
	info, err := json.Marshal(rep.Context)
	if err != nil {
		return fmt.Errorf("encode report context: %w", err)
	}

	err = r.queries.InsertReport(ctx, dbgen.InsertReportParams{
		ID: rep.ID, UserID: rep.UserID, ConversationID: rep.ConversationID, Kind: string(rep.Kind),
		Status: string(rep.Status),
		Title:  rep.Title, Summary: rep.Summary, Context: info, CreatedAt: rep.CreatedAt, UpdatedAt: rep.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert report: %w", err)
	}

	return nil
}

func (r *Repository) ListReports(ctx context.Context, status domain.ReportStatus, limit int) ([]domain.Report, error) {
	rows, err := r.queries.ListReports(ctx, dbgen.ListReportsParams{Status: string(status), RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select reports: %w", err)
	}

	return reports(rows)
}

func (r *Repository) UpdateReportStatus(
	ctx context.Context, id uuid.UUID, status domain.ReportStatus, at time.Time,
) error {
	n, err := r.queries.UpdateReportStatus(ctx, dbgen.UpdateReportStatusParams{
		ID: id, Status: string(status),
		UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("update report: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) InsertPendingAction(ctx context.Context, a domain.PendingAction) error {
	cardIDs, questions := a.CardIDs, a.Questions
	if cardIDs == nil {
		cardIDs = []string{}
	}

	if questions == nil {
		questions = []string{}
	}

	err := r.queries.InsertPendingAction(ctx, dbgen.InsertPendingActionParams{
		ID: a.ID, UserID: a.UserID, ConversationID: a.ConversationID, Kind: string(a.Kind), DeckID: a.DeckID,
		DeckName: a.DeckName,
		CardIds:  cardIDs, Questions: questions, ExpiresAt: a.ExpiresAt, CreatedAt: a.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert pending action: %w", err)
	}

	return nil
}

func reports(rows []dbgen.ConciergeReport) ([]domain.Report, error) {
	out := make([]domain.Report, 0, len(rows))
	for _, row := range rows {
		var info domain.ReportContext
		if err := json.Unmarshal(row.Context, &info); err != nil {
			return nil, fmt.Errorf("decode report context: %w", err)
		}

		out = append(out, domain.Report{
			ID: row.ID, UserID: row.UserID, ConversationID: row.ConversationID, Kind: domain.ReportKind(row.Kind),
			Status: domain.ReportStatus(row.Status),
			Title:  row.Title, Summary: row.Summary, Context: info, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}

	return out, nil
}

func (r *Repository) OpenReports(
	ctx context.Context, kind domain.ReportKind, since time.Time, limit int,
) ([]domain.Report, error) {
	rows, err := r.queries.OpenReports(ctx, dbgen.OpenReportsParams{
		Kind: string(kind), CreatedAt: since,
		RowLimit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("select open reports: %w", err)
	}

	return reports(rows)
}

func pending(a dbgen.ConciergePendingAction) domain.PendingAction {
	return domain.PendingAction{
		ID: a.ID, UserID: a.UserID, ConversationID: a.ConversationID, Kind: domain.ActionKind(a.Kind), DeckID: a.DeckID,
		DeckName: a.DeckName,
		CardIDs:  a.CardIds, Questions: a.Questions, ExpiresAt: a.ExpiresAt, CreatedAt: a.CreatedAt,
	}
}

func (r *Repository) LivePendingAction(
	ctx context.Context, userID, conversationID uuid.UUID, now time.Time,
) (domain.PendingAction, error) {
	a, err := r.queries.LivePendingAction(ctx, dbgen.LivePendingActionParams{
		ConversationID: conversationID,
		UserID:         userID, ExpiresAt: now,
	})
	if err != nil {
		return domain.PendingAction{}, notFound(err, "select pending action")
	}

	return pending(a), nil
}

func (r *Repository) TakePendingAction(ctx context.Context, userID, id uuid.UUID) (domain.PendingAction, error) {
	a, err := r.queries.TakePendingAction(ctx, dbgen.TakePendingActionParams{ID: id, UserID: userID})
	if err != nil {
		return domain.PendingAction{}, notFound(err, "take pending action")
	}

	return pending(a), nil
}

func (r *Repository) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	reports, err := r.queries.DeleteUserReports(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete reports: %w", err)
	}

	if _, err := r.queries.DeleteUserClassifications(ctx, userID); err != nil {
		return 0, fmt.Errorf("delete classifications: %w", err)
	}

	conversations, err := r.queries.DeleteUserConversations(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete conversations: %w", err)
	}

	return int(reports + conversations), nil
}

func (r *Repository) DeleteConversationsBefore(ctx context.Context, before time.Time) (int, error) {
	n, err := r.queries.DeleteConversationsBefore(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("delete old conversations: %w", err)
	}

	return int(n), nil
}

func (r *Repository) UserConversations(
	ctx context.Context, userID uuid.UUID, limit int,
) ([]domain.ConversationSummary, error) {
	rows, err := r.queries.ListUserConversations(ctx, dbgen.ListUserConversationsParams{
		UserID: userID, RowLimit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("select conversations: %w", err)
	}

	out := make([]domain.ConversationSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.ConversationSummary{
			ID: row.ID, Title: row.Title, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			Messages: int(row.Messages),
		})
	}

	return out, nil
}

func (r *Repository) UserMessages(
	ctx context.Context, userID uuid.UUID, conversationID *uuid.UUID, before time.Time, limit int,
) ([]domain.LoggedMessage, error) {
	rows, err := r.queries.ListUserMessages(ctx, dbgen.ListUserMessagesParams{
		UserID: userID, ConversationID: conversationID, Before: before, RowLimit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("select user messages: %w", err)
	}

	out := make([]domain.LoggedMessage, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.LoggedMessage{
			Message: domain.Message{
				ID: row.ID, ConversationID: row.ConversationID, UserID: userID, Role: domain.Role(row.Role),
				Text: row.Text, CreatedAt: row.CreatedAt,
			},
			Route: domain.Route(row.Route),
		})
	}

	return out, nil
}

func (r *Repository) UserReports(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Report, error) {
	rows, err := r.queries.ListUserReports(ctx, dbgen.ListUserReportsParams{UserID: userID, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select user reports: %w", err)
	}

	return reports(rows)
}
