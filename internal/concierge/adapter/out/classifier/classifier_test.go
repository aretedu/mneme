package classifier_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-ai"
	"github.com/aretedu/mneme-ai/aitest"

	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/classifier"
	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
)

func TestQuestionsCoverEveryRouteInBothOrders(t *testing.T) {
	qs := classifier.Questions()
	require.Len(t, qs, 5)
	first, reversed := qs[0], qs[1]
	require.Len(t, first.Options, len(domain.Routes))
	require.Equal(t, first.Options[0].Name, reversed.Options[len(reversed.Options)-1].Name)
	for _, o := range first.Options {
		require.NotEmpty(t, o.What, o.Name)
		require.NotEmpty(t, o.NotFor, o.Name)
		require.GreaterOrEqual(t, len(o.Examples), 3, o.Name)
	}
	require.Equal(t, ai.YesNo, qs[3].Kind)
}

func TestClassifyAveragesBothOrders(t *testing.T) {
	fake := &aitest.Classifier{Respond: func(c ai.Classification) (ai.Verdict, error) {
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
