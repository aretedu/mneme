package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/help"
	"github.com/aretedu/mneme-assistant/internal/concierge/replies"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-assistant/internal/concierge"

var (
	decisions = telemetry.Counter(instrumentation, "mneme.concierge.decisions", "{message}", "Classified messages by route and decision")
	reports   = telemetry.Counter(instrumentation, "mneme.concierge.reports", "{report}", "Reports escalated to developers by kind")
	outcomes  = telemetry.Counter(instrumentation, "mneme.concierge.outcomes", "{message}", "Agent results by kind")
	shortcuts = telemetry.Counter(instrumentation, "mneme.concierge.shortcuts", "{message}", "Messages answered from Jev decisions without a generative model")
	guarded   = telemetry.Counter(instrumentation, "mneme.concierge.guarded", "{message}", "Messages stopped by the Jev injection gate")
)

const duplicateWindow = 14 * 24 * time.Hour

type Settings struct {
	Thresholds      domain.Thresholds
	DailyLimit      int
	Allowance       Allowance
	MaxText         int
	HistoryTurns    int
	ConversationTTL time.Duration
	ActionTTL       time.Duration
	Retention       time.Duration
	Developers      map[uuid.UUID]bool
}

type Service struct {
	decks      Decks
	help       *help.Book
	repo       Repository
	classifier Classifier
	actor      Actor
	notifier   Notifier
	book       *replies.Book
	now        Clock
	newID      IDs
	settings   Settings
}

func NewService(repo Repository, classifier Classifier, actor Actor, notifier Notifier, book *replies.Book, now Clock, newID IDs, settings Settings) *Service {
	return &Service{repo: repo, classifier: classifier, actor: actor, notifier: notifier, book: book, now: now, newID: newID, settings: settings}
}

func (s *Service) WithDecks(d Decks) *Service {
	s.decks = d
	return s
}

func (s *Service) WithHelp(b *help.Book) *Service {
	s.help = b
	return s
}

type Status struct {
	Enabled   bool `json:"enabled"`
	Actions   bool `json:"actions"`
	Developer bool `json:"developer"`
	Remaining int  `json:"remaining"`
	Daily     int  `json:"daily"`
}

func (s *Service) dayStart() time.Time {
	now := s.now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) daily(ctx context.Context, userID uuid.UUID) int {
	if s.settings.Allowance == nil {
		return s.settings.DailyLimit
	}
	return s.settings.Allowance(ctx, userID)
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID) (Status, error) {
	used, err := s.repo.CountUserMessagesSince(ctx, userID, s.dayStart())
	if err != nil {
		return Status{}, err
	}
	daily := s.daily(ctx, userID)
	return Status{
		Enabled:   s.classifier != nil,
		Actions:   s.actor != nil,
		Developer: s.settings.Developers[userID],
		Remaining: max(0, daily-used),
		Daily:     daily,
	}, nil
}

type ChatInput struct {
	ConversationID *uuid.UUID
	New            bool
	Text           string
	Page           domain.Page
	ClientErrors   []domain.ClientError
	UserAgent      string
	AppVersion     string
}

type PendingView struct {
	ID        uuid.UUID         `json:"id"`
	Kind      domain.ActionKind `json:"kind"`
	Deck      string            `json:"deck"`
	Cards     int               `json:"cards"`
	Questions []string          `json:"questions,omitempty"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

type ChatOutput struct {
	ConversationID uuid.UUID
	Reply          domain.Message
	Route          domain.Route
	Clarify        domain.Clarify
	Pending        *PendingView
	ReportID       *uuid.UUID
}

func (s *Service) validate(in ChatInput) error {
	text := strings.TrimSpace(in.Text)
	switch {
	case text == "":
		return &domain.ValidationError{Message: "write a message"}
	case !utf8.ValidString(text):
		return &domain.ValidationError{Message: "the message is not valid text"}
	case utf8.RuneCountInString(text) > s.settings.MaxText:
		return &domain.ValidationError{Message: fmt.Sprintf("the message is longer than %d characters", s.settings.MaxText)}
	case len(in.ClientErrors) > 10:
		return &domain.ValidationError{Message: "too many client errors"}
	case len(in.Page.Route) > 200 || len(in.Page.DeckID) > 64 || len(in.UserAgent) > 400 || len(in.AppVersion) > 64:
		return &domain.ValidationError{Message: "context fields are too long"}
	}
	for _, e := range in.ClientErrors {
		if len(e.Method) > 10 || len(e.Path) > 300 || len(e.At) > 40 {
			return &domain.ValidationError{Message: "client error fields are too long"}
		}
	}
	return nil
}

func (s *Service) conversation(ctx context.Context, userID uuid.UUID, in ChatInput) (domain.Conversation, error) {
	now := s.now()
	if in.ConversationID != nil && !in.New {
		c, err := s.repo.GetConversation(ctx, userID, *in.ConversationID)
		if err == nil {
			return c, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return domain.Conversation{}, err
		}
	}
	if !in.New {
		c, err := s.repo.LatestConversation(ctx, userID, now.Add(-s.settings.ConversationTTL))
		if err == nil {
			return c, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return domain.Conversation{}, err
		}
	}
	c := domain.Conversation{ID: s.newID(), UserID: userID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.InsertConversation(ctx, c); err != nil {
		return domain.Conversation{}, err
	}
	return c, nil
}

func turns(ms []domain.Message) []Turn {
	out := make([]Turn, 0, len(ms))
	for _, m := range ms {
		out = append(out, Turn{Role: m.Role, Text: m.Text})
	}
	return out
}

func (s *Service) reply(ctx context.Context, conv *domain.Conversation, text string) (domain.Message, error) {
	m := domain.Message{ID: s.newID(), ConversationID: conv.ID, UserID: conv.UserID, Role: domain.RoleAssistant, Text: text, CreatedAt: s.now()}
	if err := s.repo.InsertMessage(ctx, m); err != nil {
		return domain.Message{}, err
	}
	conv.UpdatedAt = m.CreatedAt
	if err := s.repo.UpdateConversation(ctx, *conv); err != nil {
		return domain.Message{}, err
	}
	return m, nil
}

func (s *Service) render(key, seed string, tone domain.Tone, vars replies.Vars) string {
	if tone.Heated() && s.book.Has(key+".heated") {
		key += ".heated"
	}
	return s.book.Render(key, seed, vars)
}

func (s *Service) Chat(ctx context.Context, userID uuid.UUID, in ChatInput) (ChatOutput, error) {
	if s.classifier == nil {
		return ChatOutput{}, domain.ErrDisabled
	}
	if err := s.validate(in); err != nil {
		return ChatOutput{}, err
	}
	text := strings.TrimSpace(in.Text)
	used, err := s.repo.CountUserMessagesSince(ctx, userID, s.dayStart())
	if err != nil {
		return ChatOutput{}, err
	}
	if used >= s.daily(ctx, userID) {
		return ChatOutput{}, domain.ErrDailyLimit
	}
	conv, err := s.conversation(ctx, userID, in)
	if err != nil {
		return ChatOutput{}, err
	}
	recent, err := s.repo.RecentMessages(ctx, conv.ID, s.settings.HistoryTurns)
	if err != nil {
		return ChatOutput{}, err
	}

	var pending *domain.PendingAction
	if a, err := s.repo.LivePendingAction(ctx, userID, conv.ID, s.now()); err == nil {
		pending = &a
	} else if !errors.Is(err, domain.ErrNotFound) {
		return ChatOutput{}, err
	}

	clarified := conv.Awaiting == domain.AwaitingClarify
	combined := text
	if clarified && conv.PendingText != "" {
		combined = conv.PendingText + "\n" + text
	}
	prev := turns(recent)
	if len(prev) > 4 {
		prev = prev[len(prev)-4:]
	}
	classifyIn := ClassifyInput{Text: combined, Previous: prev, Page: in.Page, ClientErrors: in.ClientErrors}
	if pending != nil {
		classifyIn.Text = text
		classifyIn.Pending = &PendingInfo{Kind: pending.Kind, Deck: pending.DeckName, Cards: len(pending.CardIDs)}
	}
	scores, err := s.classifier.Classify(ctx, classifyIn)
	if errors.Is(err, domain.ErrBusy) {
		return ChatOutput{ConversationID: conv.ID, Reply: domain.Message{ID: s.newID(), ConversationID: conv.ID, Role: domain.RoleAssistant, Text: s.book.Render("busy", text, nil), CreatedAt: s.now()}}, nil
	}
	if err != nil {
		return ChatOutput{}, fmt.Errorf("classify: %w", err)
	}

	userMsg := domain.Message{ID: s.newID(), ConversationID: conv.ID, UserID: userID, Role: domain.RoleUser, Text: text, CreatedAt: s.now()}
	if err := s.repo.InsertMessage(ctx, userMsg); err != nil {
		return ChatOutput{}, err
	}
	decision := domain.Decide(scores, s.settings.Thresholds, clarified)
	if err := s.repo.InsertClassification(ctx, domain.Classification{MessageID: userMsg.ID, UserID: userID, Scores: scores, Decision: decision, CreatedAt: s.now()}); err != nil {
		return ChatOutput{}, err
	}
	decided := string(decision.Route)
	if decision.Clarify != domain.ClarifyNone {
		decided = "clarify"
	}
	decisions.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.decision", decided), attribute.Bool("mneme.uncertain", decision.Uncertain), attribute.String("mneme.tone", string(scores.Tone))))

	seed := userMsg.ID.String()
	if pending != nil {
		if answer := domain.ConfirmAnswer(scores, s.settings.Thresholds); answer != domain.AnswerOther {
			a, err := s.repo.TakePendingAction(ctx, userID, pending.ID)
			if err == nil {
				shortcuts.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.shortcut", "confirm_"+string(answer))))
				return s.settle(ctx, conv, a, answer == domain.AnswerApprove)
			}
			if !errors.Is(err, domain.ErrNotFound) {
				return ChatOutput{}, err
			}
		}
	}
	out := ChatOutput{ConversationID: conv.ID, Route: decision.Route, Clarify: decision.Clarify}
	conv.Awaiting, conv.PendingText = domain.AwaitingNothing, ""

	if decision.Injection && decision.Route != domain.RouteUIBug && decision.Route != domain.RouteEdgeCase {
		guarded.Add(ctx, 1)
		out.Route, out.Clarify = domain.RouteNoise, domain.ClarifyNone
		out.Reply, err = s.reply(ctx, &conv, s.book.Render("guard.injection", seed, nil))
		return out, err
	}

	if decision.Clarify != domain.ClarifyNone {
		conv.Awaiting, conv.PendingText = domain.AwaitingClarify, combined
		out.Reply, err = s.reply(ctx, &conv, s.book.Render("clarify."+string(decision.Clarify), seed, nil))
		return out, err
	}

	history := append(turns(recent), Turn{Role: domain.RoleUser, Text: text})
	ctxInfo := domain.ReportContext{
		Route: decision.Route, Tone: scores.Tone, Scores: scores.Route, AboutMneme: scores.AboutMneme, HasTarget: scores.HasTarget,
		Uncertain: decision.Uncertain, Page: in.Page, ClientErrors: in.ClientErrors, UserAgent: in.UserAgent, AppVersion: in.AppVersion,
		Messages: userTexts(history), Severity: scores.Severity,
	}

	var replyText string
	switch decision.Route {
	case domain.RouteSmallTalk:
		shortcuts.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.shortcut", "social_"+string(decision.Social))))
		replyText = s.render("social."+string(decision.Social), seed, scores.Tone, nil)
	case domain.RouteFeedback:
		id, err := s.escalate(ctx, conv, domain.ReportFeedback, combined, history, ctxInfo, Writeup{})
		if err != nil {
			return ChatOutput{}, err
		}
		out.ReportID = &id
		replyText = s.render("feedback.taken", seed, scores.Tone, nil)
	case domain.RouteNoise:
		key := "noise.ignored"
		if scores.Tone == domain.ToneAbusive {
			key = "noise.abusive"
		}
		replyText = s.book.Render(key, seed, nil)
	case domain.RouteUIBug, domain.RouteEdgeCase:
		kind := domain.ReportUIBug
		key := "bug.escalated"
		if decision.Route == domain.RouteEdgeCase {
			kind, key = domain.ReportEdgeCase, "edge.escalated"
		}
		id, err := s.escalate(ctx, conv, kind, combined, history, ctxInfo, Writeup{})
		if err != nil {
			return ChatOutput{}, err
		}
		out.ReportID = &id
		replyText = s.render(key, seed, scores.Tone, nil)
	case domain.RouteBusinessBlocked, domain.RouteRequest:
		act := ActInput{Route: decision.Route, Text: combined, History: history, Page: in.Page}
		if answer, ok := s.shortcut(ctx, userID, &act, prev, seed); ok {
			replyText = answer
			break
		}
		replyText, err = s.act(ctx, conv, &out, act, ctxInfo, seed, scores.Tone)
		if err != nil {
			return ChatOutput{}, err
		}
	}
	out.Reply, err = s.reply(ctx, &conv, replyText)
	return out, err
}

func userTexts(ts []Turn) []string {
	var out []string
	for _, t := range ts {
		if t.Role == domain.RoleUser {
			out = append(out, t.Text)
		}
	}
	if len(out) > 5 {
		out = out[len(out)-5:]
	}
	return out
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

func (s *Service) escalate(ctx context.Context, conv domain.Conversation, kind domain.ReportKind, text string, history []Turn, info domain.ReportContext, w Writeup) (uuid.UUID, error) {
	if w.Title == "" && s.actor != nil {
		described, err := s.actor.Describe(ctx, kind, text, history)
		if err != nil {
			slog.WarnContext(ctx, "report write-up failed", "err", err)
		} else {
			w = described
		}
	}
	if strings.TrimSpace(w.Title) == "" {
		w.Title = text
	}
	if strings.TrimSpace(w.Summary) == "" {
		w.Summary = text
	}
	now := s.now()
	info.DuplicateOf = s.duplicateOf(ctx, kind, w, now)
	convID := conv.ID
	r := domain.Report{
		ID: s.newID(), UserID: conv.UserID, ConversationID: &convID, Kind: kind, Status: domain.StatusNew,
		Title: clip(w.Title, 120), Summary: clip(w.Summary, 4000), Context: info, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.InsertReport(ctx, r); err != nil {
		return uuid.UUID{}, err
	}
	reports.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.kind", string(kind))))
	if s.notifier != nil && info.DuplicateOf == nil {
		if err := s.notifier.Notify(ctx, r); err != nil {
			slog.WarnContext(ctx, "report notification failed", "report", r.ID, "err", err)
		}
	}
	return r.ID, nil
}

func (s *Service) act(ctx context.Context, conv domain.Conversation, out *ChatOutput, in ActInput, info domain.ReportContext, seed string, tone domain.Tone) (string, error) {
	if s.actor == nil {
		return s.book.Render("agent.off", seed, nil), nil
	}
	result, err := s.actor.Act(ctx, conv.UserID, in)
	if errors.Is(err, domain.ErrBusy) {
		return s.book.Render("busy", seed, nil), nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "agent failed", "err", err)
		return s.book.Render("busy", seed, nil), nil
	}
	return s.result(ctx, conv, out, result, info, seed, tone)
}

func (s *Service) result(ctx context.Context, conv domain.Conversation, out *ChatOutput, r ActResult, info domain.ReportContext, seed string, tone domain.Tone) (string, error) {
	outcomes.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.result", string(r.Kind))))
	switch r.Kind {
	case ResultDone:
		return s.facts(r, seed), nil
	case ResultQuestion:
		return s.book.Render("agent.question", seed, replies.Vars{"text": strings.TrimSpace(r.Text)}), nil
	case ResultLocked:
		return s.book.Render("locked", seed, replies.Vars{"deck": r.Deck}), nil
	case ResultRefused:
		return s.book.Render("agent.refused", seed, nil), nil
	case ResultConfirm:
		if r.Pending == nil {
			return "", errors.New("confirm result without an action")
		}
		a := *r.Pending
		a.ID, a.UserID, a.ConversationID = s.newID(), conv.UserID, conv.ID
		a.CreatedAt = s.now()
		a.ExpiresAt = a.CreatedAt.Add(s.settings.ActionTTL)
		if err := s.repo.InsertPendingAction(ctx, a); err != nil {
			return "", err
		}
		out.Pending = &PendingView{ID: a.ID, Kind: a.Kind, Deck: a.DeckName, Cards: len(a.CardIDs), Questions: a.Questions, ExpiresAt: a.ExpiresAt}
		vars := replies.Vars{"deck": a.DeckName, "cards": replies.Count(len(a.CardIDs)), "cards_acc": replies.CardsAccusative(len(a.CardIDs))}
		return s.book.Render("confirm."+string(a.Kind), seed, vars), nil
	case ResultEscalate, ResultFailed, ResultNoProgress:
		info.ToolErrors = r.ToolErrors
		id, err := s.escalate(ctx, conv, domain.ReportFailedTask, strings.Join(info.Messages, "\n"), nil, info, Writeup{Title: r.Title, Summary: r.Summary})
		if err != nil {
			return "", err
		}
		out.ReportID = &id
		prefix := ""
		if len(r.Facts) > 0 {
			prefix = s.facts(r, seed) + " "
		}
		return prefix + s.render("failed.escalated", seed, tone, nil), nil
	}
	return "", fmt.Errorf("unknown agent result %q", r.Kind)
}

func (s *Service) facts(r ActResult, seed string) string {
	parts := make([]string, 0, len(r.Facts))
	for i, f := range r.Facts {
		vars := replies.Vars{"deck": f.Deck, "cards": replies.Count(f.Cards), "cards_acc": replies.CardsAccusative(f.Cards)}
		parts = append(parts, s.book.Render("done."+string(f.Kind), fmt.Sprintf("%s-%d", seed, i), vars))
	}
	if strings.TrimSpace(r.Text) != "" && len(parts) == 0 {
		return s.book.Render("done.read", seed, replies.Vars{"text": strings.TrimSpace(r.Text)})
	}
	return strings.Join(parts, " ")
}

func (s *Service) Confirm(ctx context.Context, userID, actionID uuid.UUID, approve bool) (ChatOutput, error) {
	a, err := s.repo.TakePendingAction(ctx, userID, actionID)
	if err != nil {
		return ChatOutput{}, err
	}
	conv, err := s.repo.GetConversation(ctx, userID, a.ConversationID)
	if err != nil {
		return ChatOutput{}, err
	}
	return s.settle(ctx, conv, a, approve)
}

func (s *Service) settle(ctx context.Context, conv domain.Conversation, a domain.PendingAction, approve bool) (ChatOutput, error) {
	seed := a.ID.String()
	out := ChatOutput{ConversationID: conv.ID}
	var text string
	var err error
	switch {
	case !approve:
		text = s.book.Render("action.cancelled", seed, nil)
	case s.now().After(a.ExpiresAt):
		text = s.book.Render("action.expired", seed, nil)
	case s.actor == nil:
		text = s.book.Render("agent.off", seed, nil)
	default:
		r, err := s.actor.Execute(ctx, conv.UserID, a)
		if err != nil {
			slog.ErrorContext(ctx, "confirmed action failed", "err", err)
			text = s.book.Render("busy", seed, nil)
			break
		}
		info := domain.ReportContext{Route: domain.RouteRequest, Messages: []string{fmt.Sprintf("confirmed %s in deck %s", a.Kind, a.DeckID)}}
		text, err = s.result(ctx, conv, &out, r, info, seed, domain.ToneNeutral)
		if err != nil {
			return ChatOutput{}, err
		}
	}
	out.Reply, err = s.reply(ctx, &conv, text)
	return out, err
}

type History struct {
	ConversationID *uuid.UUID       `json:"conversationId"`
	Messages       []domain.Message `json:"messages"`
}

func (s *Service) History(ctx context.Context, userID uuid.UUID) (History, error) {
	c, err := s.repo.LatestConversation(ctx, userID, s.now().Add(-s.settings.ConversationTTL))
	if errors.Is(err, domain.ErrNotFound) {
		return History{Messages: []domain.Message{}}, nil
	}
	if err != nil {
		return History{}, err
	}
	ms, err := s.repo.RecentMessages(ctx, c.ID, 50)
	if err != nil {
		return History{}, err
	}
	return History{ConversationID: &c.ID, Messages: ms}, nil
}

func (s *Service) Reports(ctx context.Context, userID uuid.UUID, status domain.ReportStatus) ([]domain.Report, error) {
	if !s.settings.Developers[userID] {
		return nil, domain.ErrForbidden
	}
	if status != "" && !status.Valid() {
		return nil, &domain.ValidationError{Message: "unknown status"}
	}
	return s.repo.ListReports(ctx, status, 200)
}

func (s *Service) SetReportStatus(ctx context.Context, userID, id uuid.UUID, status domain.ReportStatus) error {
	if !s.settings.Developers[userID] {
		return domain.ErrForbidden
	}
	if !status.Valid() {
		return &domain.ValidationError{Message: "unknown status"}
	}
	return s.repo.UpdateReportStatus(ctx, id, status, s.now())
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.DeleteUserData(ctx, userID)
}

func (s *Service) Cleanup(ctx context.Context) (int, error) {
	return s.repo.DeleteConversationsBefore(ctx, s.now().Add(-s.settings.Retention))
}
