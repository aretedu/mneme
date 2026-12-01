package usecase_test

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/replies"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
)

type memRepo struct {
	mu              sync.Mutex
	conversations   map[uuid.UUID]domain.Conversation
	messages        []domain.Message
	classifications []domain.Classification
	reports         []domain.Report
	pending         map[uuid.UUID]domain.PendingAction
}

func newRepo() *memRepo {
	return &memRepo{conversations: map[uuid.UUID]domain.Conversation{}, pending: map[uuid.UUID]domain.PendingAction{}}
}

func (r *memRepo) LatestConversation(_ context.Context, userID uuid.UUID, since time.Time) (domain.Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var best *domain.Conversation
	for _, c := range r.conversations {
		if c.UserID == userID && !c.UpdatedAt.Before(since) && (best == nil || c.UpdatedAt.After(best.UpdatedAt)) {
			c := c
			best = &c
		}
	}
	if best == nil {
		return domain.Conversation{}, domain.ErrNotFound
	}
	return *best, nil
}

func (r *memRepo) GetConversation(_ context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[id]
	if !ok || c.UserID != userID {
		return domain.Conversation{}, domain.ErrNotFound
	}
	return c, nil
}

func (r *memRepo) InsertConversation(_ context.Context, c domain.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conversations[c.ID] = c
	return nil
}

func (r *memRepo) UpdateConversation(ctx context.Context, c domain.Conversation) error {
	return r.InsertConversation(ctx, c)
}

func (r *memRepo) InsertMessage(_ context.Context, m domain.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, m)
	return nil
}

func (r *memRepo) RecentMessages(_ context.Context, conversationID uuid.UUID, limit int) ([]domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Message
	for _, m := range r.messages {
		if m.ConversationID == conversationID {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (r *memRepo) CountUserMessagesSince(_ context.Context, userID uuid.UUID, since time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, m := range r.messages {
		if m.UserID == userID && m.Role == domain.RoleUser && !m.CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) InsertClassification(_ context.Context, c domain.Classification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.classifications = append(r.classifications, c)
	return nil
}

func (r *memRepo) InsertReport(_ context.Context, rep domain.Report) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reports = append(r.reports, rep)
	return nil
}

func (r *memRepo) ListReports(_ context.Context, status domain.ReportStatus, _ int) ([]domain.Report, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Report
	for _, rep := range r.reports {
		if status == "" || rep.Status == status {
			out = append(out, rep)
		}
	}
	return out, nil
}

func (r *memRepo) UpdateReportStatus(_ context.Context, id uuid.UUID, status domain.ReportStatus, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.reports {
		if r.reports[i].ID == id {
			r.reports[i].Status, r.reports[i].UpdatedAt = status, at
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *memRepo) InsertPendingAction(_ context.Context, a domain.PendingAction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending[a.ID] = a
	return nil
}

func (r *memRepo) TakePendingAction(_ context.Context, userID, id uuid.UUID) (domain.PendingAction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.pending[id]
	if !ok || a.UserID != userID {
		return domain.PendingAction{}, domain.ErrNotFound
	}
	delete(r.pending, id)
	return a, nil
}

func (r *memRepo) DeleteUserData(_ context.Context, userID uuid.UUID) (int, error) {
	return 0, nil
}

func (r *memRepo) DeleteConversationsBefore(context.Context, time.Time) (int, error) {
	return 0, nil
}

type fakeClassifier struct {
	scores []domain.Scores
	err    error
	inputs []usecase.ClassifyInput
}

func (f *fakeClassifier) Classify(_ context.Context, in usecase.ClassifyInput) (domain.Scores, error) {
	f.inputs = append(f.inputs, in)
	if f.err != nil {
		return domain.Scores{}, f.err
	}
	s := f.scores[0]
	if len(f.scores) > 1 {
		f.scores = f.scores[1:]
	}
	return s, nil
}

type fakeActor struct {
	result   usecase.ActResult
	executed usecase.ActResult
	err      error
	acts     []usecase.ActInput
	runs     []domain.PendingAction
	describe usecase.Writeup
}

func (f *fakeActor) Act(_ context.Context, _ uuid.UUID, in usecase.ActInput) (usecase.ActResult, error) {
	f.acts = append(f.acts, in)
	return f.result, f.err
}

func (f *fakeActor) Execute(_ context.Context, _ uuid.UUID, a domain.PendingAction) (usecase.ActResult, error) {
	f.runs = append(f.runs, a)
	return f.executed, nil
}

func (f *fakeActor) Describe(context.Context, domain.ReportKind, string, []usecase.Turn) (usecase.Writeup, error) {
	return f.describe, nil
}

type fakeNotifier struct{ sent []domain.Report }

func (f *fakeNotifier) Notify(_ context.Context, r domain.Report) error {
	f.sent = append(f.sent, r)
	return nil
}

var user = uuid.NewV7()

func route(r domain.Route, p float64, tone domain.Tone, about, target float64) domain.Scores {
	m := map[domain.Route]float64{}
	for _, x := range domain.Routes {
		m[x] = (1 - p) / 4
	}
	m[r] = p
	return domain.Scores{Route: m, Tone: tone, AboutMneme: about, HasTarget: target}
}

type env struct {
	svc      *usecase.Service
	repo     *memRepo
	cls      *fakeClassifier
	actor    *fakeActor
	notifier *fakeNotifier
	now      *time.Time
}

func setup(t *testing.T, actor *fakeActor, scores ...domain.Scores) env {
	t.Helper()
	book, err := replies.Ukrainian()
	require.NoError(t, err)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	e := env{repo: newRepo(), cls: &fakeClassifier{scores: scores}, actor: actor, notifier: &fakeNotifier{}, now: &now}
	clock := func() time.Time { *e.now = e.now.Add(time.Second); return *e.now }
	settings := usecase.Settings{
		Thresholds: domain.DefaultThresholds, DailyLimit: 5, MaxText: 2000, HistoryTurns: 8,
		ConversationTTL: 24 * time.Hour, ActionTTL: 10 * time.Minute, Retention: 90 * 24 * time.Hour,
		Developers: map[uuid.UUID]bool{user: true},
	}
	var a usecase.Actor
	if actor != nil {
		a = actor
	}
	e.svc = usecase.NewService(e.repo, e.cls, a, e.notifier, book, clock, uuid.NewV7, settings)
	return e
}

func chat(t *testing.T, e env, text string) usecase.ChatOutput {
	t.Helper()
	out, err := e.svc.Chat(context.Background(), user, usecase.ChatInput{Text: text, Page: domain.Page{Route: "/decks/d1"}, ClientErrors: []domain.ClientError{{Method: "POST", Path: "/api/decks", Status: 500}}})
	require.NoError(t, err)
	return out
}

func TestUIBugIsEscalatedWithContext(t *testing.T) {
	e := setup(t, &fakeActor{describe: usecase.Writeup{Title: "Кнопка «Зберегти» не реагує", Summary: "На сторінці набору кнопка не працює."}}, route(domain.RouteUIBug, 0.92, domain.ToneAngry, 0.95, 0.8))
	out := chat(t, e, "кнопка зберегти знову мертва, дістало")
	require.Equal(t, domain.RouteUIBug, out.Route)
	require.NotNil(t, out.ReportID)
	require.Len(t, e.repo.reports, 1)
	rep := e.repo.reports[0]
	require.Equal(t, domain.ReportUIBug, rep.Kind)
	require.Equal(t, "Кнопка «Зберегти» не реагує", rep.Title)
	require.Equal(t, "/decks/d1", rep.Context.Page.Route)
	require.Equal(t, 500, rep.Context.ClientErrors[0].Status)
	require.Equal(t, domain.ToneAngry, rep.Context.Tone)
	require.Len(t, e.notifier.sent, 1)
	book, _ := replies.Ukrainian()
	require.Contains(t, book.Variants("bug.escalated.heated"), out.Reply.Text)
	require.Len(t, e.repo.classifications, 1)
}

func TestBusinessBlockedDoesTheTaskWithoutNotifyingDevelopers(t *testing.T) {
	actor := &fakeActor{result: usecase.ActResult{Kind: usecase.ResultDone, Facts: []usecase.Fact{{Kind: usecase.FactCreatedDeck, Deck: "Дієслова", Cards: 3}}}}
	e := setup(t, actor, route(domain.RouteBusinessBlocked, 0.9, domain.ToneFrustrated, 0.95, 0.7))
	out := chat(t, e, "не можу створити набір з дієсловами go, be, have")
	require.Empty(t, e.repo.reports)
	require.Empty(t, e.notifier.sent)
	require.Contains(t, out.Reply.Text, "Дієслова")
	require.Equal(t, domain.RouteBusinessBlocked, actor.acts[0].Route)
}

func TestNoiseIsIgnoredPolitely(t *testing.T) {
	e := setup(t, &fakeActor{}, route(domain.RouteNoise, 0.97, domain.ToneNeutral, 0.02, 0))
	out := chat(t, e, "ааааа")
	require.Equal(t, domain.RouteNoise, out.Route)
	require.Empty(t, e.repo.reports)
	require.Empty(t, e.actor.acts)
	require.NotEmpty(t, out.Reply.Text)
}

func TestClarifyThenRouteWithBothMessages(t *testing.T) {
	actor := &fakeActor{describe: usecase.Writeup{Title: "t", Summary: "s"}}
	e := setup(t, actor,
		route(domain.RouteUIBug, 0.5, domain.ToneFrustrated, 0.9, 0.6),
		route(domain.RouteUIBug, 0.55, domain.ToneFrustrated, 0.9, 0.6),
	)
	first := chat(t, e, "не виходить зберегти")
	require.Equal(t, domain.ClarifyBugOrTask, first.Clarify)
	require.Empty(t, e.repo.reports)

	second := chat(t, e, "натискаю, і нічого")
	require.Equal(t, first.ConversationID, second.ConversationID)
	require.Equal(t, "не виходить зберегти\nнатискаю, і нічого", e.cls.inputs[1].Text)
	require.Len(t, e.repo.reports, 1)
	require.True(t, e.repo.reports[0].Context.Uncertain)
	require.Equal(t, []string{"не виходить зберегти", "натискаю, і нічого"}, e.repo.reports[0].Context.Messages)
}

func TestDeleteNeedsConfirmation(t *testing.T) {
	pending := &domain.PendingAction{Kind: domain.ActionDeleteDeck, DeckID: "d1", DeckName: "Старе"}
	actor := &fakeActor{
		result:   usecase.ActResult{Kind: usecase.ResultConfirm, Pending: pending},
		executed: usecase.ActResult{Kind: usecase.ResultDone, Facts: []usecase.Fact{{Kind: usecase.FactDeletedDeck, Deck: "Старе"}}},
	}
	e := setup(t, actor, route(domain.RouteRequest, 0.95, domain.ToneNeutral, 0.95, 0.8))
	out := chat(t, e, "видали набір Старе")
	require.NotNil(t, out.Pending)
	require.Equal(t, "Старе", out.Pending.Deck)
	require.Empty(t, actor.runs)

	other, err := e.svc.Confirm(context.Background(), uuid.NewV7(), out.Pending.ID, true)
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Empty(t, other.Reply.Text)

	done, err := e.svc.Confirm(context.Background(), user, out.Pending.ID, true)
	require.NoError(t, err)
	require.Len(t, actor.runs, 1)
	require.Contains(t, done.Reply.Text, "Старе")
	_, err = e.svc.Confirm(context.Background(), user, out.Pending.ID, true)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestExpiredActionIsNotRun(t *testing.T) {
	actor := &fakeActor{result: usecase.ActResult{Kind: usecase.ResultConfirm, Pending: &domain.PendingAction{Kind: domain.ActionDeleteCards, DeckID: "d1", DeckName: "A", CardIDs: []string{"c1"}}}}
	e := setup(t, actor, route(domain.RouteRequest, 0.95, domain.ToneNeutral, 0.95, 0.8))
	out := chat(t, e, "видали картку cat")
	*e.now = e.now.Add(time.Hour)
	done, err := e.svc.Confirm(context.Background(), user, out.Pending.ID, true)
	require.NoError(t, err)
	require.Empty(t, actor.runs)
	book, _ := replies.Ukrainian()
	require.Contains(t, book.Variants("action.expired"), done.Reply.Text)
}

func TestUnexpectedAgentFailureIsEscalated(t *testing.T) {
	actor := &fakeActor{result: usecase.ActResult{Kind: usecase.ResultFailed, Title: "create_deck failed", ToolErrors: []string{"cards: internal"}}}
	e := setup(t, actor, route(domain.RouteBusinessBlocked, 0.9, domain.ToneNeutral, 0.9, 0.7))
	out := chat(t, e, "не можу створити набір")
	require.NotNil(t, out.ReportID)
	require.Equal(t, domain.ReportFailedTask, e.repo.reports[0].Kind)
	require.Equal(t, []string{"cards: internal"}, e.repo.reports[0].Context.ToolErrors)
}

func TestLockedDeckIsExplained(t *testing.T) {
	actor := &fakeActor{result: usecase.ActResult{Kind: usecase.ResultLocked, Deck: "Фізика"}}
	e := setup(t, actor, route(domain.RouteRequest, 0.95, domain.ToneNeutral, 0.95, 0.8))
	out := chat(t, e, "додай картку у фізику")
	require.Contains(t, out.Reply.Text, "Фізика")
	require.Empty(t, e.repo.reports)
}

func TestWithoutActorRequestsAreDeclined(t *testing.T) {
	e := setup(t, nil, route(domain.RouteRequest, 0.95, domain.ToneNeutral, 0.95, 0.8))
	out := chat(t, e, "створи набір")
	book, _ := replies.Ukrainian()
	require.Contains(t, book.Variants("agent.off"), out.Reply.Text)
}

func TestBusyClassifierDoesNotSpendTheLimit(t *testing.T) {
	e := setup(t, &fakeActor{})
	e.cls.err = domain.ErrBusy
	out := chat(t, e, "привіт")
	require.NotEmpty(t, out.Reply.Text)
	st, err := e.svc.Status(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, 5, st.Remaining)
}

func TestDailyLimitAndValidation(t *testing.T) {
	scores := route(domain.RouteNoise, 0.97, domain.ToneNeutral, 0.01, 0)
	e := setup(t, &fakeActor{}, scores)
	for range 5 {
		chat(t, e, "тест")
	}
	_, err := e.svc.Chat(context.Background(), user, usecase.ChatInput{Text: "ще"})
	require.ErrorIs(t, err, domain.ErrDailyLimit)
	_, err = e.svc.Chat(context.Background(), uuid.NewV7(), usecase.ChatInput{Text: "   "})
	var v *domain.ValidationError
	require.True(t, errors.As(err, &v))
}

func TestReportsAreForDevelopersOnly(t *testing.T) {
	e := setup(t, &fakeActor{describe: usecase.Writeup{Title: "t"}}, route(domain.RouteEdgeCase, 0.9, domain.ToneNeutral, 0.9, 0.8))
	chat(t, e, "імпорт 20000 карток зависає")
	list, err := e.svc.Reports(context.Background(), user, domain.StatusNew)
	require.NoError(t, err)
	require.Len(t, list, 1)
	_, err = e.svc.Reports(context.Background(), uuid.NewV7(), "")
	require.ErrorIs(t, err, domain.ErrForbidden)
	require.NoError(t, e.svc.SetReportStatus(context.Background(), user, list[0].ID, domain.StatusFixed))
	require.ErrorIs(t, e.svc.SetReportStatus(context.Background(), uuid.NewV7(), list[0].ID, domain.StatusFixed), domain.ErrForbidden)
}

func TestDisabledWithoutClassifier(t *testing.T) {
	book, _ := replies.Ukrainian()
	svc := usecase.NewService(newRepo(), nil, nil, nil, book, time.Now, uuid.NewV7, usecase.Settings{DailyLimit: 1, MaxText: 10})
	_, err := svc.Chat(context.Background(), user, usecase.ChatInput{Text: "x"})
	require.ErrorIs(t, err, domain.ErrDisabled)
}

func TestDailyLimitFollowsThePlan(t *testing.T) {
	scores := route(domain.RouteNoise, 0.97, domain.ToneNeutral, 0.01, 0)
	e := setup(t, &fakeActor{}, scores)
	book, err := replies.Ukrainian()
	require.NoError(t, err)
	clock := func() time.Time { *e.now = e.now.Add(time.Second); return *e.now }
	e.svc = usecase.NewService(e.repo, e.cls, nil, e.notifier, book, clock, uuid.NewV7, usecase.Settings{
		Thresholds: domain.DefaultThresholds, DailyLimit: 5, MaxText: 2000, HistoryTurns: 8,
		ConversationTTL: 24 * time.Hour, ActionTTL: 10 * time.Minute, Retention: 90 * 24 * time.Hour,
		Allowance: func(context.Context, uuid.UUID) int { return 2 },
	})
	chat(t, e, "тест")
	chat(t, e, "тест")
	_, err = e.svc.Chat(context.Background(), user, usecase.ChatInput{Text: "ще"})
	require.ErrorIs(t, err, domain.ErrDailyLimit)
	st, err := e.svc.Status(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, 2, st.Daily)
	require.Equal(t, 0, st.Remaining)
}
