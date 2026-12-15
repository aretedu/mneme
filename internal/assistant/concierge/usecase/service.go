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

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/help"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
	"github.com/aretedu/mneme/internal/assistant/textguard"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/assistant/concierge"

var (
	decisions = telemetry.Counter(instrumentation, "mneme.concierge.decisions", "{message}",
		"Classified messages by route and decision")
	reports = telemetry.Counter(instrumentation, "mneme.concierge.reports", "{report}",
		"Reports escalated to developers by kind")
	outcomes  = telemetry.Counter(instrumentation, "mneme.concierge.outcomes", "{message}", "Agent results by kind")
	shortcuts = telemetry.Counter(instrumentation, "mneme.concierge.shortcuts", "{message}",
		"Messages answered from Jev decisions without a generative model")
	guarded = telemetry.Counter(instrumentation, "mneme.concierge.guarded", "{message}",
		"Messages stopped by the Jev injection gate")
)

const duplicateWindow = 14 * 24 * time.Hour

type Settings struct {
	Thresholds      domain.Thresholds
	Budget          Budget
	MaxText         int
	HistoryTurns    int
	ConversationTTL time.Duration
	ActionTTL       time.Duration
	Retention       time.Duration
	StrongRetry     bool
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
	audit      audit.Recorder
}

func NewService(repo Repository, classifier Classifier, actor Actor, notifier Notifier, book *replies.Book, now Clock,
	newID IDs, settings Settings,
) *Service {
	return &Service{
		repo: repo, classifier: classifier, actor: actor, notifier: notifier, book: book, now: now,
		newID: newID, settings: settings, audit: audit.Discard,
	}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	if recorder != nil {
		s.audit = recorder
	}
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
}

func (s *Service) Status(ctx context.Context, _ uuid.UUID) (Status, error) {
	return Status{
		Enabled:   s.classifier != nil,
		Actions:   s.actor != nil,
		Developer: auth.IsAdmin(ctx),
	}, nil
}

func (s *Service) begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error) {
	if s.settings.Budget == nil {
		return ctx, true, nil
	}

	bound, ok, err := s.settings.Budget.Begin(ctx, userID)
	if err != nil {
		return ctx, false, fmt.Errorf("check ai budget: %w", err)
	}

	return bound, ok, nil
}

type ChatInput struct {
	ConversationID *uuid.UUID
	New            bool
	Text           string
	Page           domain.Page
	ClientErrors   []domain.ClientError
	UserAgent      string
	AppVersion     string
	Timezone       string
	Ask            domain.AskMode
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
	Suggestions    []string
	Decks          []DeckLink
}

type DeckLink struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func deckLinks(facts []Fact) []DeckLink {
	var out []DeckLink

	seen := map[string]bool{}
	for _, f := range facts {
		if f.Kind == FactDeletedDeck || f.DeckID == "" || seen[f.DeckID] {
			continue
		}

		seen[f.DeckID] = true
		out = append(out, DeckLink{ID: f.DeckID, Name: f.Deck})
	}

	return out
}

func (s *Service) validate(in ChatInput) error {
	text := strings.TrimSpace(in.Text)
	switch {
	case text == "":
		return &domain.ValidationError{Message: "write a message"}
	case !utf8.ValidString(text):
		return &domain.ValidationError{Message: "the message is not valid text"}
	case utf8.RuneCountInString(text) > s.settings.MaxText:
		return &domain.ValidationError{Message: fmt.Sprintf("the message is longer than %d characters",
			s.settings.MaxText)}
	case len(in.ClientErrors) > 10:
		return &domain.ValidationError{Message: "too many client errors"}
	case len(in.Page.Route) > 200 || len(in.Page.DeckID) > 64 || len(in.UserAgent) > 400 || len(in.AppVersion) > 64:
		return &domain.ValidationError{Message: "context fields are too long"}
	case in.Ask != "" && !in.Ask.Valid():
		return &domain.ValidationError{Message: "ask must be guess, brief or detailed"}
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
	m := domain.Message{
		ID: s.newID(), ConversationID: conv.ID, UserID: conv.UserID, Role: domain.RoleAssistant,
		Text: text, CreatedAt: s.now(),
	}
	if err := s.repo.InsertMessage(ctx, m); err != nil {
		return domain.Message{}, err
	}

	conv.UpdatedAt = m.CreatedAt
	if err := s.repo.UpdateConversation(ctx, *conv); err != nil {
		return domain.Message{}, err
	}

	return m, nil
}

func (s *Service) Chat(ctx context.Context, userID uuid.UUID, in ChatInput) (ChatOutput, error) {
	if s.classifier == nil {
		return ChatOutput{}, domain.ErrDisabled
	}

	if err := s.validate(in); err != nil {
		return ChatOutput{}, err
	}

	text, hidden := textguard.Unhide(strings.TrimSpace(in.Text))

	ctx, ok, err := s.begin(ctx, userID)
	if err != nil {
		return ChatOutput{}, err
	}

	if !ok {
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
	answering := conv.Awaiting == domain.AwaitingAnswer

	combined := text
	if (clarified || answering) && conv.PendingText != "" {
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

	Report(ctx, "classify", "Читаю повідомлення")

	scores, err := s.classifier.Classify(ctx, classifyIn)
	if errors.Is(err, domain.ErrBusy) {
		return ChatOutput{
			ConversationID: conv.ID,
			Reply: domain.Message{
				ID: s.newID(), ConversationID: conv.ID, Role: domain.RoleAssistant,
				Text: s.book.Render("busy", text, nil), CreatedAt: s.now(),
			},
		}, nil
	}

	if err != nil {
		return ChatOutput{}, fmt.Errorf("classify: %w", err)
	}

	if hidden {
		scores.Injection, scores.InjectedBy = 1, domain.InjectedByHiddenText
	}

	userMsg := domain.Message{
		ID: s.newID(), ConversationID: conv.ID, UserID: userID, Role: domain.RoleUser, Text: text,
		CreatedAt: s.now(),
	}
	if err := s.repo.InsertMessage(ctx, userMsg); err != nil {
		return ChatOutput{}, err
	}

	decision := domain.Decide(scores, s.settings.Thresholds, clarified)
	if answering {
		decision = domain.AnswerToQuestion(decision)
	}

	s.audit.Record(ctx, userID, "chat_message", audit.Subject{Type: "conversation", ID: conv.ID.String()},
		map[string]any{
			"messageId": userMsg.ID.String(), "route": string(decision.Route), "chars": utf8.RuneCountInString(text),
		})

	if err := s.repo.InsertClassification(ctx, domain.Classification{
		MessageID: userMsg.ID, UserID: userID,
		Scores: scores, Decision: decision, CreatedAt: s.now(),
	}); err != nil {
		return ChatOutput{}, err
	}

	decided := string(decision.Route)
	if decision.Clarify != domain.ClarifyNone {
		decided = "clarify"
	}

	decisions.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.decision", decided),
		attribute.Bool("mneme.uncertain", decision.Uncertain), attribute.String("mneme.tone", string(scores.Tone))))

	seed := userMsg.ID.String()

	v := voice{
		message: combined, seed: seed, tone: scores.Tone, recent: assistantTexts(recent),
		hour: localHour(s.now(), in.Timezone),
	}
	if pending != nil {
		if answer := domain.ConfirmAnswer(scores, s.settings.Thresholds); answer != domain.AnswerOther {
			a, err := s.repo.TakePendingAction(ctx, userID, pending.ID)
			if err == nil {
				shortcuts.Add(ctx, 1,
					metric.WithAttributes(attribute.String("mneme.shortcut", "confirm_"+string(answer))))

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
		guarded.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.injection", scores.InjectedBy)))
		out.Route, out.Clarify = domain.RouteNoise, domain.ClarifyNone
		out.Reply, err = s.reply(ctx, &conv, s.say(v, "guard.injection", nil))

		return out, err
	}

	if decision.Clarify != domain.ClarifyNone {
		conv.Awaiting, conv.PendingText = domain.AwaitingClarify, combined
		out.Reply, err = s.reply(ctx, &conv, s.say(v, "clarify."+string(decision.Clarify), nil))

		return out, err
	}

	history := append(turns(recent), Turn{Role: domain.RoleUser, Text: text})
	ctxInfo := domain.ReportContext{
		Route: decision.Route, Tone: scores.Tone, Scores: scores.Route, AboutMneme: scores.AboutMneme,
		HasTarget: scores.HasTarget,
		Uncertain: decision.Uncertain, Page: in.Page, ClientErrors: in.ClientErrors, UserAgent: in.UserAgent,
		AppVersion: in.AppVersion,
		Messages:   userTexts(history), Severity: scores.Severity,
	}

	var replyText string

	switch decision.Route {
	case domain.RouteSmallTalk:
		shortcuts.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.shortcut",
			"social_"+string(decision.Social))))
		replyText = s.say(v, "social."+string(decision.Social), nil)
		out.Suggestions = s.chips(string(decision.Social))
	case domain.RouteFeedback:
		id, err := s.escalate(ctx, conv, domain.ReportFeedback, combined, history, ctxInfo, Writeup{})
		if err != nil {
			return ChatOutput{}, err
		}

		out.ReportID = &id
		replyText = s.say(v, "feedback.taken", nil)
	case domain.RouteNoise:
		key := "noise.ignored"
		if scores.Tone == domain.ToneAbusive {
			key = "noise.abusive"
		}

		replyText = s.say(v, key, nil)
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
		replyText = s.say(v, key, nil)
	case domain.RouteBusinessBlocked, domain.RouteRequest:
		act := ActInput{Route: decision.Route, Text: combined, History: history, Page: in.Page, Ask: in.Ask}
		if answer, chips, ok := s.shortcut(ctx, userID, &act, prev, v); ok {
			replyText, out.Suggestions = answer, s.chips(chips)
			break
		}

		replyText, err = s.act(ctx, &conv, &out, act, ctxInfo, v)
		if err != nil {
			return ChatOutput{}, err
		}
	}

	out.Reply, err = s.reply(context.WithoutCancel(ctx), &conv, replyText)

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

func (s *Service) escalate(ctx context.Context, conv domain.Conversation, kind domain.ReportKind, text string,
	history []Turn, info domain.ReportContext, w Writeup,
) (uuid.UUID, error) {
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
	s.audit.Record(ctx, conv.UserID, "report_filed", audit.Subject{Type: "report", ID: r.ID.String()},
		map[string]any{"kind": string(kind), "title": r.Title})

	if s.notifier != nil && info.DuplicateOf == nil {
		if err := s.notifier.Notify(ctx, r); err != nil {
			slog.WarnContext(ctx, "report notification failed", "report", r.ID, "err", err)
		}
	}

	return r.ID, nil
}

func (s *Service) act(
	ctx context.Context, conv *domain.Conversation, out *ChatOutput, in ActInput, info domain.ReportContext, v voice,
) (string, error) {
	if s.actor == nil {
		return s.say(v, "agent.off", nil), nil
	}

	Report(ctx, "act", "Працюю з наборами")

	result, err := s.actor.Act(ctx, conv.UserID, in)
	if errors.Is(err, domain.ErrBusy) {
		return s.say(v, "busy", nil), nil
	}

	if err != nil {
		slog.ErrorContext(ctx, "agent failed", "err", err)
		return s.say(v, "busy", nil), nil
	}

	if s.retryStronger(ctx, in, result) {
		in.Strong = true
		Report(ctx, "strong", "Передаю потужнішій моделі")

		again, err := s.actor.Act(ctx, conv.UserID, in)
		switch {
		case err == nil:
			result = again
		case errors.Is(err, domain.ErrBusy):
		default:
			slog.ErrorContext(ctx, "strong agent failed", "err", err)
		}
	}

	if result.Kind == ResultQuestion {
		conv.Awaiting, conv.PendingText = domain.AwaitingAnswer, in.Text
	}

	return s.result(ctx, *conv, out, result, info, v)
}

func (s *Service) result(
	ctx context.Context, conv domain.Conversation, out *ChatOutput, r ActResult, info domain.ReportContext, v voice,
) (string, error) {
	outcomes.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.result", string(r.Kind))))

	out.Decks = deckLinks(r.Facts)
	switch r.Kind {
	case ResultDone:
		return s.written(ctx, v, r), nil
	case ResultQuestion:
		return s.asked(ctx, v, r), nil
	case ResultLocked:
		return s.say(v, "locked", replies.Vars{"deck": r.Deck}), nil
	case ResultCancelled:
		prefix := ""
		if len(r.Facts) > 0 {
			prefix = s.facts(r, v) + " "
		}

		return prefix + s.say(v, "agent.stopped", nil), nil
	case ResultRefused:
		return s.say(v, "agent.refused", nil), nil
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

		out.Pending = &PendingView{
			ID: a.ID, Kind: a.Kind, Deck: a.DeckName, Cards: len(a.CardIDs),
			Questions: a.Questions, ExpiresAt: a.ExpiresAt,
		}
		vars := replies.Vars{
			"deck": a.DeckName, "cards": replies.Count(len(a.CardIDs)),
			"cards_acc": replies.CardsAccusative(len(a.CardIDs)),
		}

		return s.say(v, "confirm."+string(a.Kind), vars), nil
	case ResultEscalate, ResultFailed, ResultNoProgress:
		info.ToolErrors = r.ToolErrors

		id, err := s.escalate(ctx, conv, domain.ReportFailedTask, strings.Join(info.Messages, "\n"), nil, info,
			Writeup{Title: r.Title, Summary: r.Summary})
		if err != nil {
			return "", err
		}

		out.ReportID = &id

		prefix := ""
		if len(r.Facts) > 0 {
			prefix = s.facts(r, v) + " "
		}

		return prefix + s.say(v, "failed.escalated", nil), nil
	}

	return "", fmt.Errorf("unknown agent result %q", r.Kind)
}

func (s *Service) facts(r ActResult, v voice) string {
	parts := make([]string, 0, len(r.Facts))
	for i, f := range r.Facts {
		vars := replies.Vars{
			"deck": f.Deck, "cards": replies.Count(f.Cards),
			"cards_acc": replies.CardsAccusative(f.Cards), "folder": f.Folder,
		}

		key := "done." + string(f.Kind)
		if f.Kind == FactMovedDeck && f.Folder == "" {
			key += "_root"
		}

		parts = append(parts, s.say(v.reseed(fmt.Sprintf("%s-%d", v.seed, i)), key, vars))
	}

	return strings.Join(parts, " ")
}

func (s *Service) Confirm(ctx context.Context, userID, actionID uuid.UUID, approve bool) (ChatOutput, error) {
	bound, ok, err := s.begin(ctx, userID)
	if err != nil {
		return ChatOutput{}, err
	}

	if !ok && approve {
		return ChatOutput{}, domain.ErrDailyLimit
	}

	ctx = bound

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

func (s *Service) settle(
	ctx context.Context, conv domain.Conversation, a domain.PendingAction, approve bool,
) (ChatOutput, error) {
	recent, err := s.repo.RecentMessages(ctx, conv.ID, s.settings.HistoryTurns)
	if err != nil {
		return ChatOutput{}, err
	}

	v := voice{
		message: fmt.Sprintf("%s %s", a.Kind, a.DeckName), seed: a.ID.String(), tone: domain.ToneNeutral,
		recent: assistantTexts(recent), hour: -1,
	}
	out := ChatOutput{ConversationID: conv.ID}

	var text string

	switch {
	case !approve:
		text = s.say(v, "action.cancelled", nil)
	case s.now().After(a.ExpiresAt):
		text = s.say(v, "action.expired", nil)
	case s.actor == nil:
		text = s.say(v, "agent.off", nil)
	default:
		r, err := s.actor.Execute(ctx, conv.UserID, a)
		if err != nil {
			slog.ErrorContext(ctx, "confirmed action failed", "err", err)
			text = s.say(v, "busy", nil)

			break
		}

		s.audit.Record(ctx, conv.UserID, "action_executed", audit.Subject{Type: "deck", ID: a.DeckID},
			map[string]any{
				"kind": string(a.Kind), "deck": a.DeckName, "cards": len(a.CardIDs), "result": string(r.Kind),
			})

		info := domain.ReportContext{
			Route:    domain.RouteRequest,
			Messages: []string{fmt.Sprintf("confirmed %s in deck %s", a.Kind, a.DeckID)},
		}

		text, err = s.result(ctx, conv, &out, r, info, v)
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

func (s *Service) Reports(ctx context.Context, _ uuid.UUID, status domain.ReportStatus) ([]domain.Report, error) {
	if !auth.IsAdmin(ctx) {
		return nil, domain.ErrForbidden
	}

	if status != "" && !status.Valid() {
		return nil, &domain.ValidationError{Message: "unknown status"}
	}

	return s.repo.ListReports(ctx, status, 200)
}

func (s *Service) SetReportStatus(ctx context.Context, _, id uuid.UUID, status domain.ReportStatus) error {
	if !auth.IsAdmin(ctx) {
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

const (
	adminDefault = 50
	adminMax     = 200
)

func adminLimit(limit int) int {
	if limit <= 0 {
		return adminDefault
	}

	return min(limit, adminMax)
}

func (s *Service) UserConversations(
	ctx context.Context, userID uuid.UUID, limit int,
) ([]domain.ConversationSummary, error) {
	return s.repo.UserConversations(ctx, userID, adminLimit(limit))
}

func (s *Service) UserMessages(
	ctx context.Context, userID uuid.UUID, conversationID *uuid.UUID, before time.Time, limit int,
) ([]domain.LoggedMessage, error) {
	if before.IsZero() {
		before = s.now().Add(time.Minute)
	}

	return s.repo.UserMessages(ctx, userID, conversationID, before, adminLimit(limit))
}

func (s *Service) UserReports(ctx context.Context, userID uuid.UUID) ([]domain.Report, error) {
	return s.repo.UserReports(ctx, userID, adminMax)
}
