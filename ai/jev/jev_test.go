package jev_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/ai"
	"github.com/aretedu/mneme-kit/ai/jev"
)

var questions = []ai.Question{
	{Name: "route", Kind: ai.Choice, Instructions: "Куди направити?", Options: []ai.Option{
		{Name: "ui_bug", What: "кнопка не працює", Examples: []string{"кнопка мертва"}},
		{Name: "noise"},
	}},
	{Name: "about_mneme", Kind: ai.YesNo, Instructions: "Про mneme?", Yes: "так", No: "ні"},
}

func TestClassifySendsQuestionsAndReadsAnswers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/systemone", r.URL.Path)
		require.Equal(t, "Bearer key", r.Header.Get("Authorization"))
		body, _ := io.ReadAll(r.Body)

		var got map[string]any
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, "jev-1.14.0", got["model"])
		require.Equal(t, map[string]any{"message": "кнопка не тисне"}, got["state"])
		qs := got["questions"].(map[string]any)
		route := qs["route"].(map[string]any)
		require.Equal(t, "choice", route["type"])
		crit := route["criteria"].(map[string]any)
		require.Nil(t, crit["noise"])
		require.Equal(t, "кнопка не працює", crit["ui_bug"].(map[string]any)["what"])
		about := qs["about_mneme"].(map[string]any)
		require.Equal(t, "noul", about["type"])
		require.Equal(t, map[string]any{"true": "так", "false": "ні"}, about["criteria"])
		_, _ = w.Write([]byte(`{"model":"jev-1.14.0","answers":{"route":{"type":"choice","choice":"ui_bug","confidence":0.8,"probabilities":{"ui_bug":0.9,"noise":0.1}},"about_mneme":{"type":"noul","noul":0.97}},"usage":{"input_tokens":120,"output_tokens":3}}`))
	}))
	defer srv.Close()

	c := jev.New(jev.Config{Endpoint: srv.URL, APIKey: "key"})
	v, err := c.Classify(context.Background(), ai.Classification{State: map[string]string{"message": "кнопка не тисне"}, Questions: questions})
	require.NoError(t, err)
	require.Equal(t, "jev-1.14.0", v.Model)
	require.Equal(t, 120, v.InputTokens)
	require.Equal(t, "ui_bug", v.Answers["route"].Choice)
	require.InDelta(t, 0.9, v.Answers["route"].Probabilities["ui_bug"], 1e-9)
	require.InDelta(t, 0.97, v.Answers["about_mneme"].Yes, 1e-9)
}

func TestClassifyMapsErrors(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		want   error
	}{
		"rate limit": {http.StatusTooManyRequests, `{}`, ai.ErrBusy},
		"overloaded": {529, `{}`, ai.ErrBusy},
		"validation": {http.StatusUnprocessableEntity, `{"detail":[{"loc":["body","state"],"msg":"Field required","type":"missing"}]}`, ai.ErrRequest},
		"no answer":  {http.StatusOK, `{"model":"jev-1.14.0","answers":{},"usage":{"input_tokens":1}}`, ai.ErrUnusable},
		"bad noul":   {http.StatusOK, `{"model":"jev","answers":{"route":{"type":"choice","choice":"noise","probabilities":{"noise":1}},"about_mneme":{"type":"noul","noul":3}}}`, ai.ErrUnusable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			_, err := jev.New(jev.Config{Endpoint: srv.URL, APIKey: "k"}).Classify(context.Background(), ai.Classification{State: "x", Questions: questions})
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestClassifyRejectsBadQuestions(t *testing.T) {
	c := jev.New(jev.Config{Endpoint: "http://127.0.0.1:1", APIKey: "k"})
	_, err := c.Classify(context.Background(), ai.Classification{State: "x", Questions: []ai.Question{{Name: "a", Kind: ai.Choice}}})
	require.ErrorIs(t, err, ai.ErrRequest)
	_, err = c.Classify(context.Background(), ai.Classification{State: "x", Questions: []ai.Question{{Name: "a", Kind: ai.YesNo}, {Name: "a", Kind: ai.YesNo}}})
	require.ErrorIs(t, err, ai.ErrRequest)
}

func TestClassifyScoreAndConfidence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		var got map[string]any
		require.NoError(t, json.Unmarshal(body, &got))
		sev := got["questions"].(map[string]any)["severity"].(map[string]any)
		require.Equal(t, "score", sev["type"])
		require.Equal(t, []any{"дрібниця", "заважає", "блокує"}, sev["criteria"])
		_, _ = w.Write([]byte(`{"model":"jev-1.14.0","answers":{"severity":{"type":"score","score":1.6,"confidence":0.5,"legend":{},"probabilities":{"0":0.1,"1":0.2,"2":0.7}},"pick":{"type":"choice","choice":"a","confidence":0.6,"probabilities":{"a":0.8,"b":0.2}}}}`))
	}))
	defer srv.Close()
	v, err := jev.New(jev.Config{Endpoint: srv.URL, APIKey: "k"}).Classify(context.Background(), ai.Classification{State: "x", Questions: []ai.Question{
		{Name: "severity", Kind: ai.Score, Levels: []string{"дрібниця", "заважає", "блокує"}},
		{Name: "pick", Kind: ai.Choice, Options: []ai.Option{{Name: "a"}, {Name: "b"}}},
	}})
	require.NoError(t, err)
	require.InDelta(t, 1.6, v.Answers["severity"].Score, 1e-9)
	require.Equal(t, []float64{0.1, 0.2, 0.7}, v.Answers["severity"].Levels)
	require.InDelta(t, 0.6, v.Answers["pick"].Confidence, 1e-9)
}

func TestClassifyRejectsShortScale(t *testing.T) {
	_, err := jev.New(jev.Config{Endpoint: "http://127.0.0.1:1", APIKey: "k"}).Classify(context.Background(), ai.Classification{State: "x", Questions: []ai.Question{{Name: "s", Kind: ai.Score, Levels: []string{"one"}}}})
	require.ErrorIs(t, err, ai.ErrRequest)
}

func TestClassifyRetriesWhenBusy(t *testing.T) {
	calls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(529)
			return
		}

		_, _ = w.Write([]byte(`{"model":"jev-1.14.0","answers":{"route":{"type":"choice","choice":"noise","probabilities":{"noise":1}},"about_mneme":{"type":"noul","noul":0.1}}}`))
	}))
	defer srv.Close()
	v, err := jev.New(jev.Config{Endpoint: srv.URL, APIKey: "k", Backoff: time.Millisecond}).Classify(context.Background(), ai.Classification{State: "x", Questions: questions})
	require.NoError(t, err)
	require.Equal(t, 2, calls)
	require.Equal(t, "noise", v.Answers["route"].Choice)
}
