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
}

func (f *fakeModel) Generate(_ context.Context, system string, turns []editor.Turn) (editor.Answer, error) {
	f.system, f.turns = system, turns
	return f.answer, f.err
}

var limits = editor.Limits{Daily: 2, PerMinute: 10, MaxDocument: 1000, MaxMessages: 4, MaxMessageText: 50}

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
	require.Equal(t, 1, svc.Remaining(context.Background(), user))
}

func TestAskRejectsBrokenModelJSON(t *testing.T) {
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok", Document: `{"cards": [`}}, "", limits, nil, time.Now)

	answer, err := svc.Ask(context.Background(), uuid.NewV7(), ask("x"))

	require.NoError(t, err)
	require.Empty(t, answer.Document)
	require.Contains(t, answer.Reply, "зламаний JSON")
}

func TestDailyLimitAndRollover(t *testing.T) {
	now := time.Date(2026, 11, 17, 23, 0, 0, 0, time.UTC)
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok"}}, "", limits, nil, func() time.Time { return now })
	user := uuid.NewV7()

	for range 2 {
		_, err := svc.Ask(context.Background(), user, ask("x"))
		require.NoError(t, err)
	}
	_, err := svc.Ask(context.Background(), user, ask("x"))
	require.ErrorIs(t, err, editor.ErrDailyLimit)
	_, err = svc.Ask(context.Background(), uuid.NewV7(), ask("x"))
	require.NoError(t, err)

	now = now.Add(2 * time.Hour)
	require.Equal(t, 2, svc.Remaining(context.Background(), user))
}

func TestBusyModelDoesNotSpendTheLimit(t *testing.T) {
	svc := editor.NewService(&fakeModel{err: editor.ErrBusy}, "", limits, nil, time.Now)
	user := uuid.NewV7()

	_, err := svc.Ask(context.Background(), user, ask("x"))

	require.ErrorIs(t, err, editor.ErrBusy)
	require.Equal(t, 2, svc.Remaining(context.Background(), user))
}

func TestGlobalRateLimit(t *testing.T) {
	small := limits
	small.PerMinute, small.Daily = 1, 10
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

func TestDailyLimitFollowsThePlan(t *testing.T) {
	pro := uuid.NewV7()
	allowance := func(_ context.Context, userID uuid.UUID) int {
		if userID == pro {
			return 3
		}
		return 1
	}
	svc := editor.NewService(&fakeModel{answer: editor.Answer{Reply: "ok"}}, "", limits, allowance, time.Now)
	free := uuid.NewV7()

	_, err := svc.Ask(context.Background(), free, ask("x"))
	require.NoError(t, err)
	_, err = svc.Ask(context.Background(), free, ask("x"))
	require.ErrorIs(t, err, editor.ErrDailyLimit)

	for range 3 {
		_, err := svc.Ask(context.Background(), pro, ask("x"))
		require.NoError(t, err)
	}
	require.Equal(t, 3, svc.Daily(context.Background(), pro))
	require.Equal(t, 0, svc.Remaining(context.Background(), pro))
}
