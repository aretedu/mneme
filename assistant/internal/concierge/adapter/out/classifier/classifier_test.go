package classifier_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/classifier"
	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
	"github.com/aretedu/mneme-kit/ai"
	"github.com/aretedu/mneme-kit/ai/aitest"
)

func TestQuestionsCoverEveryRouteInBothOrders(t *testing.T) {
	qs := classifier.Questions(usecase.ClassifyInput{})
	require.Len(t, qs, 15)
	first, reversed := qs[0], qs[1]
	require.Len(t, first.Options, len(domain.ClassifiedRoutes))
	require.Equal(t, first.Options[0].Name, reversed.Options[len(reversed.Options)-1].Name)

	for _, o := range first.Options {
		require.NotEmpty(t, o.What, o.Name)
		require.NotEmpty(t, o.NotFor, o.Name)
		require.GreaterOrEqual(t, len(o.Examples), 3, o.Name)
	}

	require.Equal(t, ai.YesNo, qs[3].Kind)

	names := map[string]ai.QuestionKind{}
	for _, q := range qs {
		names[q.Name] = q.Kind
	}

	require.Equal(t, ai.YesNo, names["injection"])
	require.Equal(t, ai.Score, names["severity"])
	require.NotContains(t, names, "confirm")
}

func TestConfirmQuestionOnlyWithPendingActionAndApproveLast(t *testing.T) {
	qs := classifier.Questions(usecase.ClassifyInput{Pending: &usecase.PendingInfo{Kind: domain.ActionDeleteDeck, Deck: "Слова"}})
	last := qs[len(qs)-1]
	require.Equal(t, "confirm", last.Name)
	require.Contains(t, last.Instructions, "Слова")
	require.Equal(t, string(domain.AnswerApprove), last.Options[len(last.Options)-1].Name)
}

func TestFromVerdictReadsSignals(t *testing.T) {
	s, err := classifier.FromVerdict(ai.Verdict{Answers: map[string]ai.Answer{
		"route":          {Choice: "noise", Probabilities: map[string]float64{"noise": 1}},
		"route_reversed": {Choice: "noise", Probabilities: map[string]float64{"noise": 1}},
		"social":         {Yes: 0.9},
		"social_kind":    {Choice: "greeting", Probabilities: map[string]float64{"greeting": 0.9}},
		"injection":      {Yes: 0.2},
		"inject_exfil":   {Yes: 0.4},
		"severity":       {Score: 2.5},
		"confirm":        {Choice: "approve", Probabilities: map[string]float64{"approve": 0.9, "cancel": 0.05, "other": 0.05}},
	}})
	require.NoError(t, err)
	require.Equal(t, 0.9, s.Social)
	require.Equal(t, domain.SocialGreeting, s.SocialKind)
	require.Equal(t, 0.4, s.Injection)
	require.Equal(t, "inject_exfil", s.InjectedBy)
	require.Equal(t, 2.5, s.Severity)
	require.Equal(t, 0.9, s.Confirm[domain.AnswerApprove])
}

func TestClassifyAveragesBothOrders(t *testing.T) {
	fake := &aitest.Classifier{Respond: func(_ ai.Classification) (ai.Verdict, error) {
		return ai.Verdict{Model: "jev-1.14.0", Answers: map[string]ai.Answer{
			"route":          {Choice: "ui_bug", Probabilities: map[string]float64{"ui_bug": 0.8, "noise": 0.2}},
			"route_reversed": {Choice: "ui_bug", Probabilities: map[string]float64{"ui_bug": 0.6, "noise": 0.4}},
			"tone":           {Choice: "sarcastic", Probabilities: map[string]float64{"sarcastic": 0.7, "neutral": 0.3}},
			"about_mneme":    {Yes: 0.9},
			"has_target":     {Yes: 0.6},
		}}, nil
	}}
	c := classifier.New(fake, time.Now)
	s, err := c.Classify(context.Background(), usecase.ClassifyInput{
		Text:     "чудово, кнопка знову мертва",
		Previous: []usecase.Turn{{Role: domain.RoleAssistant, Text: "Що сталося?"}},
		Page:     domain.Page{Route: "/decks"},
	})
	require.NoError(t, err)
	require.InDelta(t, 0.7, s.Route[domain.RouteUIBug], 1e-9)
	require.InDelta(t, 0.3, s.Route[domain.RouteNoise], 1e-9)
	require.Equal(t, domain.ToneSarcastic, s.Tone)
	require.Equal(t, 0.9, s.AboutMneme)
	require.Equal(t, "jev-1.14.0", s.Model)
	raw, err := json.Marshal(fake.Received[0].State)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"message":"чудово, кнопка знову мертва"`)
	require.Contains(t, string(raw), `"previous":[{"role":"assistant"`)
}

func TestClassifyMapsBusyAndMissingAnswers(t *testing.T) {
	busy := classifier.New(&aitest.Classifier{Respond: func(ai.Classification) (ai.Verdict, error) { return ai.Verdict{}, ai.ErrBusy }}, time.Now)
	_, err := busy.Classify(context.Background(), usecase.ClassifyInput{Text: "x"})
	require.ErrorIs(t, err, domain.ErrBusy)
	empty := classifier.New(&aitest.Classifier{Respond: func(ai.Classification) (ai.Verdict, error) { return ai.Verdict{}, nil }}, time.Now)
	_, err = empty.Classify(context.Background(), usecase.ClassifyInput{Text: "x"})
	require.ErrorIs(t, err, ai.ErrUnusable)
}
