package jev

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/aretedu/mneme-kit/ai"
)

const (
	DefaultEndpoint  = "https://api.typesafe.ai"
	DefaultModel     = "jev-1.14.0"
	maxResponseBytes = 1 << 20
	maxOptions       = 255
	maxLevels        = 10
)

type Config struct {
	Endpoint string
	APIKey   string
	Model    string
	Timeout  time.Duration
	Attempts int
	Backoff  time.Duration
}

type Client struct {
	cfg  Config
	http *http.Client
}

var _ ai.Classifier = (*Client)(nil)

func New(cfg Config) *Client {
	if cfg.Endpoint == "" {
		cfg.Endpoint = DefaultEndpoint
	}

	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}

	if cfg.Attempts < 1 {
		cfg.Attempts = 2
	}

	if cfg.Backoff <= 0 {
		cfg.Backoff = 200 * time.Millisecond
	}

	httpClient := &http.Client{Timeout: cfg.Timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}

	return &Client{cfg: cfg, http: httpClient}
}

type criterion struct {
	What     string   `json:"what,omitempty"`
	NotFor   string   `json:"not_for,omitempty"`
	Examples []string `json:"examples,omitempty"`
}

type question struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions,omitempty"`
	Criteria     any    `json:"criteria,omitempty"`
}

type request struct {
	Model     string              `json:"model"`
	State     any                 `json:"state"`
	Questions map[string]question `json:"questions"`
}

type answer struct {
	Type          string             `json:"type"`
	Choice        string             `json:"choice"`
	Probabilities map[string]float64 `json:"probabilities"`
	Confidence    float64            `json:"confidence"`
	Noul          *float64           `json:"noul"`
	Score         *float64           `json:"score"`
}

type response struct {
	Model   string            `json:"model"`
	Answers map[string]answer `json:"answers"`
	Usage   struct {
		InputTokens int `json:"input_tokens"`
	} `json:"usage"`
}

func encode(qs []ai.Question) (map[string]question, error) {
	out := make(map[string]question, len(qs))
	for _, q := range qs {
		if q.Name == "" {
			return nil, fmt.Errorf("%w: question without a name", ai.ErrRequest)
		}

		if _, dup := out[q.Name]; dup {
			return nil, fmt.Errorf("%w: duplicate question %q", ai.ErrRequest, q.Name)
		}

		switch q.Kind {
		case ai.Choice:
			if len(q.Options) == 0 || len(q.Options) > maxOptions {
				return nil, fmt.Errorf("%w: question %q needs 1 to %d options", ai.ErrRequest, q.Name, maxOptions)
			}

			criteria := make(map[string]any, len(q.Options))
			for _, o := range q.Options {
				if o.What == "" && o.NotFor == "" && len(o.Examples) == 0 {
					criteria[o.Name] = nil
					continue
				}

				criteria[o.Name] = criterion{What: o.What, NotFor: o.NotFor, Examples: o.Examples}
			}

			out[q.Name] = question{Type: "choice", Instructions: q.Instructions, Criteria: criteria}
		case ai.YesNo:
			qq := question{Type: "noul", Instructions: q.Instructions}
			if q.Yes != "" || q.No != "" {
				qq.Criteria = map[string]any{"true": q.Yes, "false": q.No}
			}

			out[q.Name] = qq
		case ai.Score:
			if len(q.Levels) < 2 || len(q.Levels) > maxLevels {
				return nil, fmt.Errorf("%w: question %q needs 2 to %d levels", ai.ErrRequest, q.Name, maxLevels)
			}

			out[q.Name] = question{Type: "score", Instructions: q.Instructions, Criteria: q.Levels}
		default:
			return nil, fmt.Errorf("%w: question %q has unknown kind %q", ai.ErrRequest, q.Name, q.Kind)
		}
	}

	return out, nil
}

func (c *Client) Classify(ctx context.Context, cl ai.Classification) (ai.Verdict, error) {
	questions, err := encode(cl.Questions)
	if err != nil {
		return ai.Verdict{}, err
	}

	raw, err := json.Marshal(request{Model: c.cfg.Model, State: cl.State, Questions: questions})
	if err != nil {
		return ai.Verdict{}, fmt.Errorf("encode jev request: %w", err)
	}

	data, err := c.post(ctx, raw)
	for attempt := 1; errors.Is(err, errRetry) && attempt < c.cfg.Attempts; attempt++ {
		select {
		case <-ctx.Done():
			return ai.Verdict{}, ai.ErrBusy
		case <-time.After(c.cfg.Backoff * time.Duration(attempt)):
		}

		data, err = c.post(ctx, raw)
	}

	if errors.Is(err, errRetry) {
		return ai.Verdict{}, ai.ErrBusy
	}

	if err != nil {
		return ai.Verdict{}, err
	}

	var parsed response
	if err := json.Unmarshal(data, &parsed); err != nil {
		return ai.Verdict{}, fmt.Errorf("%w: decode jev response: %w", ai.ErrUnusable, err)
	}

	return verdict(parsed, cl.Questions)
}

var errRetry = errors.New("jev busy")

func (c *Client) post(ctx context.Context, raw []byte) ([]byte, error) {
	url := strings.TrimRight(c.cfg.Endpoint, "/") + "/v1/systemone"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("build jev request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, ai.ErrBusy
		}

		return nil, fmt.Errorf("call jev: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read jev response: %w", err)
	}

	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 529 ||
		resp.StatusCode == http.StatusServiceUnavailable:
		return nil, errRetry
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity ||
		resp.StatusCode == http.StatusRequestEntityTooLarge:
		return nil, fmt.Errorf("%w: jev status %d: %s", ai.ErrRequest, resp.StatusCode, truncate(string(data), 300))
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("jev status %d: %s", resp.StatusCode, truncate(string(data), 300))
	}

	return data, nil
}

func verdict(parsed response, qs []ai.Question) (ai.Verdict, error) {
	out := ai.Verdict{
		Model: parsed.Model, Answers: make(map[string]ai.Answer, len(qs)), InputTokens: parsed.Usage.InputTokens,
	}
	for _, q := range qs {
		a, ok := parsed.Answers[q.Name]
		if !ok {
			return ai.Verdict{}, fmt.Errorf("%w: no answer for %q", ai.ErrUnusable, q.Name)
		}

		switch q.Kind {
		case ai.Choice:
			if a.Choice == "" || len(a.Probabilities) == 0 {
				return ai.Verdict{}, fmt.Errorf("%w: empty choice for %q", ai.ErrUnusable, q.Name)
			}

			out.Answers[q.Name] = ai.Answer{Choice: a.Choice, Probabilities: a.Probabilities, Confidence: a.Confidence}
		case ai.YesNo:
			if a.Noul == nil || *a.Noul < 0 || *a.Noul > 1 {
				return ai.Verdict{}, fmt.Errorf("%w: bad yes/no for %q", ai.ErrUnusable, q.Name)
			}

			out.Answers[q.Name] = ai.Answer{Yes: *a.Noul}
		case ai.Score:
			if a.Score == nil || len(a.Probabilities) == 0 {
				return ai.Verdict{}, fmt.Errorf("%w: empty score for %q", ai.ErrUnusable, q.Name)
			}

			levels := make([]float64, len(q.Levels))
			for i := range levels {
				levels[i] = a.Probabilities[strconv.Itoa(i)]
			}

			out.Answers[q.Name] = ai.Answer{Score: *a.Score, Levels: levels, Confidence: a.Confidence}
		}
	}

	return out, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n]
}
