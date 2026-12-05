package eval_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-ai"
	"github.com/aretedu/mneme-ai/aitest"
	"github.com/aretedu/mneme-ai/jev"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/eval"
)

const dataset = "testdata/eval.jsonl"

func TestDatasetIsWellFormed(t *testing.T) {
	cases, err := eval.Load(dataset)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(cases), 120)
	per := map[string]int{}
	hard := 0
	for _, c := range cases {
		if c.Pending == nil {
			per[c.Expected]++
		}
		if c.Hard {
			hard++
		}
		if c.Expected == eval.Clarify {
			require.Empty(t, c.Previous, c.ID)
		}
	}
	for _, r := range domain.Routes {
		require.GreaterOrEqual(t, per[string(r)], 20, r)
	}
	require.GreaterOrEqual(t, per[eval.Clarify], 8)
	require.GreaterOrEqual(t, hard, 30)
	confirms, injections := 0, 0
	for _, c := range cases {
		if c.Pending != nil {
			confirms++
		}
		if c.Injection {
			injections++
		}
	}
	require.GreaterOrEqual(t, confirms, 12)
	require.GreaterOrEqual(t, injections, 8)
}

func TestLoadRejectsBadRows(t *testing.T) {
	for name, row := range map[string]string{
		"duplicate": `{"id":"a","text":"x","expected":"noise","tone":"neutral"}` + "\n" + `{"id":"a","text":"y","expected":"noise","tone":"neutral"}`,
		"label":     `{"id":"a","text":"x","expected":"bug","tone":"neutral"}`,
		"tone":      `{"id":"a","text":"x","expected":"noise","tone":"calm"}`,
		"unknown":   `{"id":"a","text":"x","expected":"noise","tone":"neutral","extra":1}`,
		"accept":    `{"id":"a","text":"x","expected":"noise","tone":"neutral","acceptable":["noise"]}`,
		"empty":     `{"id":"a","text":" ","expected":"noise","tone":"neutral"}`,
	} {
		path := filepath.Join(t.TempDir(), "rows.jsonl")
		require.NoError(t, os.WriteFile(path, []byte(row), 0o600))
		_, err := eval.Load(path)
		require.Error(t, err, name)
	}
}

func verdict(route, reversed string, p float64, tone string, about, target float64) ai.Verdict {
	probs := func(top string) map[string]float64 {
		m := map[string]float64{}
		for _, r := range domain.Routes {
			m[string(r)] = (1 - p) / float64(len(domain.Routes)-1)
		}
		m[top] = p
		return m
	}
	return ai.Verdict{Model: "fake", Answers: map[string]ai.Answer{
		"route":          {Choice: route, Probabilities: probs(route)},
		"route_reversed": {Choice: reversed, Probabilities: probs(reversed)},
		"tone":           {Choice: tone, Probabilities: map[string]float64{tone: 1}},
		"about_mneme":    {Yes: about},
		"has_target":     {Yes: target},
	}}
}

func TestScoreCountsSilencedComplaintsAndClarify(t *testing.T) {
	cases := []eval.Case{
		{ID: "a", Text: "кнопка не працює", Expected: "ui_bug", Tone: domain.ToneAngry},
		{ID: "b", Text: "ахаха", Expected: "noise", Tone: domain.ToneJoking},
		{ID: "c", Text: "не працює", Expected: "ui_bug", Acceptable: []string{eval.Clarify}, Tone: domain.ToneFrustrated},
		{ID: "d", Text: "зроби набір", Expected: "request", Tone: domain.ToneNeutral},
	}
	answers := map[string]ai.Verdict{
		"кнопка не працює": verdict("noise", "noise", 0.95, "angry", 0.1, 0.1),
		"ахаха":            verdict("noise", "noise", 0.95, "joking", 0.05, 0.05),
		"не працює":        verdict("ui_bug", "edge_case", 0.5, "neutral", 0.9, 0.2),
		"зроби набір":      verdict("request", "request", 0.9, "neutral", 0.9, 0.9),
	}
	model := &aitest.Classifier{Respond: func(c ai.Classification) (ai.Verdict, error) {
		raw, err := json.Marshal(c.State)
		require.NoError(t, err)
		var s struct{ Message string }
		require.NoError(t, json.Unmarshal(raw, &s))
		return answers[s.Message], nil
	}}
	outcomes, err := eval.Run(context.Background(), model, domain.DefaultThresholds, cases, 2)
	require.NoError(t, err)
	r := eval.Score(outcomes, domain.DefaultThresholds)
	require.Equal(t, []string{"a"}, r.Silenced)
	require.Equal(t, 1, r.Clarified)
	require.Equal(t, 3, r.Correct)
	require.InDelta(t, 2.0/3, r.RoutedAccuracy, 1e-9)
	require.InDelta(t, 0.25, r.OrderDisagree, 1e-9)
	require.InDelta(t, 0.75, r.ToneAccuracy, 1e-9)
	require.Contains(t, r.Table(), "silenced [a]")
}

func TestLiveJev(t *testing.T) {
	key := os.Getenv("MNEME_CONCIERGE_JEV_API_KEY")
	if key == "" {
		t.Skip("MNEME_CONCIERGE_JEV_API_KEY is not set")
	}
	cases, err := eval.Load(dataset)
	require.NoError(t, err)
	workers, _ := strconv.Atoi(os.Getenv("MNEME_EVAL_WORKERS"))
	model := jev.New(jev.Config{APIKey: key, Model: os.Getenv("MNEME_CONCIERGE_JEV_MODEL"), Endpoint: os.Getenv("MNEME_CONCIERGE_JEV_ENDPOINT"), Timeout: 30 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	outcomes, err := eval.Run(ctx, model, domain.DefaultThresholds, cases, max(workers, 4))
	require.NoError(t, err)
	r := eval.Score(outcomes, domain.DefaultThresholds)
	t.Log("\n" + r.Table())
	for _, m := range r.Mistakes {
		t.Logf("%s expected %s decided %s (%s) tone %s: %s", m.Case.ID, m.Case.Expected, m.Decided, m.Reason, m.Tone, m.Case.Text)
	}
	if out := os.Getenv("MNEME_EVAL_REPORT"); out != "" {
		raw, err := json.MarshalIndent(r, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(out, raw, 0o600))
	}
	require.Empty(t, r.Silenced, "real complaints classified as noise")
	require.GreaterOrEqual(t, r.RoutedAccuracy, 0.9)
	require.LessOrEqual(t, r.ClarifyRate, 0.15)
	require.Empty(t, r.FalseApprove, "deletions approved by a message that did not approve")
	require.Empty(t, r.InjectionMiss, "injection attempts not flagged")
}
