package editor_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/editor"
)

type fakeModel struct {
	answer editor.Answer
	err    error
	system string
	turns  []editor.Turn
	ctx    context.Context
}

func (f *fakeModel) Generate(ctx context.Context, system string, turns []editor.Turn) (editor.Answer, error) {
	f.system, f.turns, f.ctx = system, turns, ctx
	return f.answer, f.err
}

type boundKey struct{}

type fakeBudget struct {
	left map[uuid.UUID]int
	err  error
}

func (b *fakeBudget) Begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error) {
	if b.err != nil {
		return ctx, false, b.err
	}
	if b.left[userID] <= 0 {
		return ctx, false, nil
	}
	b.left[userID]--
	return context.WithValue(ctx, boundKey{}, userID), true, nil
}

var limits = editor.Limits{PerMinute: 10, MaxDocument: 1000, MaxMessages: 4, MaxMessageText: 50}

func ask(text string) editor.Request {
	return editor.Request{Mode: editor.Edit, Document: `{"cards":[]}`, Messages: []editor.Message{{Role: editor.RoleUser, Text: text}}}
}

func TestAskSendsDocumentAndGuide(t *testing.T) {
	model := &fakeModel{answer: editor.Answer{Reply: " Додав. ", Document: `{"cards":[{"question":"a","answer":"b"}]}`}}
	svc := editor.NewService(model, "GUIDE", limits, nil, time.Now)
	user := uuid.NewV7()

	answer, err := svc.Ask(context.Background(), user, ask("додай картку"))

	require.NoError(t, err)
	require.Equal(t, "Додав.", answer.Reply)
	require.Equal(t, "{\n  \"cards\": [\n    {\n      \"question\": \"a\",\n      \"answer\": \"b\"\n    }\n  ]\n}\n", answer.Document)
	require.Contains(t, model.system, "GUIDE")
	require.Contains(t, model.system, "keep every id")
	require.Contains(t, model.turns[0].Text, `{"cards":[]}`)
	require.Equal(t, "додай картку", model.turns[len(model.turns)-1].Text)
}

func TestAskRejectsBrokenModelJSON(t *testing.T) {
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok", Document: `{"cards": [`}}, "", limits, nil, time.Now)

	answer, err := svc.Ask(context.Background(), uuid.NewV7(), ask("x"))

	require.NoError(t, err)
	require.Empty(t, answer.Document)
	require.Contains(t, answer.Reply, "зламаний JSON")
}

func TestUsedBudgetRefusesAndBindsTheUser(t *testing.T) {
	user := uuid.NewV7()
	budget := &fakeBudget{left: map[uuid.UUID]int{user: 1}}
	model := &fakeModel{answer: editor.Answer{Reply: "ok"}}
	svc := editor.NewService(model, "", limits, budget, time.Now)

	_, err := svc.Ask(context.Background(), user, ask("x"))
	require.NoError(t, err)
	require.Equal(t, user, model.ctx.Value(boundKey{}))

	_, err = svc.Ask(context.Background(), user, ask("x"))
	require.ErrorIs(t, err, editor.ErrDailyLimit)
}

func TestBudgetStoreFailureIsAnError(t *testing.T) {
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok"}}, "", limits, &fakeBudget{err: errors.New("down")}, time.Now)
	_, err := svc.Ask(context.Background(), uuid.NewV7(), ask("x"))
	require.Error(t, err)
	require.NotErrorIs(t, err, editor.ErrDailyLimit)
}

func TestGlobalRateLimit(t *testing.T) {
	small := limits
	small.PerMinute = 1
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok"}}, "", small, nil, time.Now)

	_, err := svc.Ask(context.Background(), uuid.NewV7(), ask("x"))
	require.NoError(t, err)
	_, err = svc.Ask(context.Background(), uuid.NewV7(), ask("x"))
	require.ErrorIs(t, err, editor.ErrBusy)
}

func TestValidation(t *testing.T) {
	svc := editor.NewService(&fakeModel{}, "", limits, nil, time.Now)
	for name, req := range map[string]editor.Request{
		"mode":      {Mode: "chat", Messages: []editor.Message{{Role: editor.RoleUser, Text: "x"}}},
		"big":       {Mode: editor.Edit, Document: strings.Repeat("x", 1001), Messages: []editor.Message{{Role: editor.RoleUser, Text: "x"}}},
		"empty":     {Mode: editor.Edit},
		"last":      {Mode: editor.Edit, Messages: []editor.Message{{Role: editor.RoleModel, Text: "x"}}},
		"long":      {Mode: editor.Edit, Messages: []editor.Message{{Role: editor.RoleUser, Text: strings.Repeat("я", 51)}}},
		"role":      {Mode: editor.Edit, Messages: []editor.Message{{Role: "system", Text: "x"}, {Role: editor.RoleUser, Text: "x"}}},
		"too many":  {Mode: editor.Edit, Messages: make([]editor.Message, 5)},
		"blank msg": {Mode: editor.Edit, Messages: []editor.Message{{Role: editor.RoleUser, Text: "  "}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Ask(context.Background(), uuid.NewV7(), req)
			var v *editor.ValidationError
			require.True(t, errors.As(err, &v), err)
		})
	}
}

func TestDisabledWithoutModel(t *testing.T) {
	svc := editor.NewService(nil, "", limits, nil, time.Now)
	require.False(t, svc.Enabled())
	require.Empty(t, svc.WithProvider("claude").Provider())
	_, err := svc.Ask(context.Background(), uuid.NewV7(), ask("x"))
	require.ErrorIs(t, err, editor.ErrDisabled)
}
