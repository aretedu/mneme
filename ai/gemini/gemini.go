package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/aretedu/mneme-kit/ai"
)

const (
	DefaultEndpoint  = "https://generativelanguage.googleapis.com"
	DefaultModel     = "gemini-2.5-flash"
	maxResponseBytes = 4 << 20
)

type Config struct {
	Endpoint string
	APIKey   string
	Model    string
	Timeout  time.Duration
}

type Client struct {
	cfg  Config
	http *http.Client
}

var _ ai.Generator = (*Client)(nil)

func New(cfg Config) *Client {
	if cfg.Endpoint == "" {
		cfg.Endpoint = DefaultEndpoint
	}

	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}

	httpClient := &http.Client{Timeout: cfg.Timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}

	return &Client{cfg: cfg, http: httpClient}
}

type part struct {
	Text string `json:"text"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type schema struct {
	Type       string            `json:"type"`
	Properties map[string]schema `json:"properties,omitempty"`
	Required   []string          `json:"required,omitempty"`
	Nullable   bool              `json:"nullable,omitempty"`
}

type generationConfig struct {
	ResponseMimeType string  `json:"responseMimeType,omitempty"`
	ResponseSchema   *schema `json:"responseSchema,omitempty"`
	Temperature      float64 `json:"temperature"`
	MaxOutputTokens  int     `json:"maxOutputTokens,omitempty"`
}

type request struct {
	SystemInstruction content          `json:"systemInstruction"`
	Contents          []content        `json:"contents"`
	GenerationConfig  generationConfig `json:"generationConfig"`
}

type response struct {
	ModelVersion string `json:"modelVersion"`
	Candidates   []struct {
		Content      content `json:"content"`
		FinishReason string  `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		ThoughtsTokenCount   int `json:"thoughtsTokenCount"`
	} `json:"usageMetadata"`
}

func convert(s ai.Schema) schema {
	out := schema{Type: strings.ToUpper(s.Type), Required: s.Required, Nullable: s.Nullable}
	if len(s.Properties) > 0 {
		out.Properties = make(map[string]schema, len(s.Properties))
		for k, v := range s.Properties {
			out.Properties[k] = convert(v)
		}
	}

	return out
}

func role(r ai.Role) string {
	if r == ai.RoleAssistant {
		return "model"
	}

	return "user"
}

func (c *Client) Generate(ctx context.Context, p ai.Prompt) (ai.Generated, error) {
	body := request{
		SystemInstruction: content{Parts: []part{{Text: p.System}}},
		GenerationConfig:  generationConfig{Temperature: p.Temperature, MaxOutputTokens: p.MaxTokens},
	}
	if p.Schema != nil {
		s := convert(*p.Schema)
		body.GenerationConfig.ResponseMimeType = "application/json"
		body.GenerationConfig.ResponseSchema = &s
	}

	for _, t := range p.Turns {
		body.Contents = append(body.Contents, content{Role: role(t.Role), Parts: []part{{Text: t.Text}}})
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return ai.Generated{}, fmt.Errorf("encode gemini request: %w", err)
	}

	url := strings.TrimRight(c.cfg.Endpoint, "/") + "/v1beta/models/" + c.cfg.Model + ":generateContent"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return ai.Generated{}, fmt.Errorf("build gemini request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return ai.Generated{}, ai.ErrBusy
		}

		return ai.Generated{}, fmt.Errorf("call gemini: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return ai.Generated{}, fmt.Errorf("read gemini response: %w", err)
	}

	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable:
		return ai.Generated{}, ai.ErrBusy
	case resp.StatusCode == http.StatusBadRequest:
		return ai.Generated{}, fmt.Errorf("%w: gemini status 400: %s", ai.ErrRequest, truncate(string(data), 300))
	case resp.StatusCode != http.StatusOK:
		return ai.Generated{}, fmt.Errorf("gemini status %d: %s", resp.StatusCode, truncate(string(data), 300))
	}

	var parsed response
	if err := json.Unmarshal(data, &parsed); err != nil {
		return ai.Generated{}, fmt.Errorf("%w: decode gemini response: %w", ai.ErrUnusable, err)
	}

	if parsed.PromptFeedback != nil && parsed.PromptFeedback.BlockReason != "" {
		return ai.Generated{}, ai.ErrRefused
	}

	if len(parsed.Candidates) == 0 {
		return ai.Generated{}, ai.ErrUnusable
	}

	candidate := parsed.Candidates[0]

	var text strings.Builder
	for _, pt := range candidate.Content.Parts {
		text.WriteString(pt.Text)
	}

	model := parsed.ModelVersion
	if model == "" {
		model = c.cfg.Model
	}

	usage := ai.Usage{
		InputTokens:  parsed.UsageMetadata.PromptTokenCount,
		OutputTokens: parsed.UsageMetadata.CandidatesTokenCount + parsed.UsageMetadata.ThoughtsTokenCount,
	}

	return ai.Generated{
		Model: model, Text: text.String(), Truncated: candidate.FinishReason == "MAX_TOKENS", Usage: usage,
	}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n]
}
