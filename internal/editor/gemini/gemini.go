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

	"github.com/aretedu/mneme-assistant/internal/editor"
)

const maxResponseBytes = 4 << 20

type Config struct {
	Endpoint        string
	APIKey          string
	Model           string
	Timeout         time.Duration
	MaxOutputTokens int
}

type Client struct {
	cfg  Config
	http *http.Client
}

var _ editor.Model = (*Client)(nil)

func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}}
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
	ResponseMimeType string  `json:"responseMimeType"`
	ResponseSchema   schema  `json:"responseSchema"`
	Temperature      float64 `json:"temperature"`
	MaxOutputTokens  int     `json:"maxOutputTokens"`
}

type request struct {
	SystemInstruction content          `json:"systemInstruction"`
	Contents          []content        `json:"contents"`
	GenerationConfig  generationConfig `json:"generationConfig"`
}

type response struct {
	Candidates []struct {
		Content      content `json:"content"`
		FinishReason string  `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
}

type answer struct {
	Reply    string  `json:"reply"`
	Document *string `json:"document"`
}

func (c *Client) Generate(ctx context.Context, system string, turns []editor.Turn) (editor.Answer, error) {
	body := request{
		SystemInstruction: content{Parts: []part{{Text: system}}},
		GenerationConfig: generationConfig{
			ResponseMimeType: "application/json",
			ResponseSchema: schema{
				Type: "OBJECT",
				Properties: map[string]schema{
					"reply":    {Type: "STRING"},
					"document": {Type: "STRING", Nullable: true},
				},
				Required: []string{"reply"},
			},
			Temperature:     0.3,
			MaxOutputTokens: c.cfg.MaxOutputTokens,
		},
	}
	for _, t := range turns {
		body.Contents = append(body.Contents, content{Role: string(t.Role), Parts: []part{{Text: t.Text}}})
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return editor.Answer{}, fmt.Errorf("encode gemini request: %w", err)
	}
	url := strings.TrimRight(c.cfg.Endpoint, "/") + "/v1beta/models/" + c.cfg.Model + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return editor.Answer{}, fmt.Errorf("build gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.cfg.APIKey)
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return editor.Answer{}, editor.ErrBusy
		}
		return editor.Answer{}, fmt.Errorf("call gemini: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return editor.Answer{}, fmt.Errorf("read gemini response: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable:
		return editor.Answer{}, editor.ErrBusy
	case resp.StatusCode != http.StatusOK:
		return editor.Answer{}, fmt.Errorf("gemini status %d: %s", resp.StatusCode, truncate(string(data), 300))
	}

	var parsed response
	if err := json.Unmarshal(data, &parsed); err != nil {
		return editor.Answer{}, fmt.Errorf("decode gemini response: %w", err)
	}
	if parsed.PromptFeedback != nil && parsed.PromptFeedback.BlockReason != "" {
		return editor.Answer{}, editor.ErrModel
	}
	if len(parsed.Candidates) == 0 {
		return editor.Answer{}, editor.ErrModel
	}
	candidate := parsed.Candidates[0]
	var text strings.Builder
	for _, p := range candidate.Content.Parts {
		text.WriteString(p.Text)
	}
	if candidate.FinishReason == "MAX_TOKENS" {
		return editor.Answer{Reply: "Документ завеликий, щоб змінити його за один раз. Попросіть менші зміни або розбийте колоду."}, nil
	}
	var out answer
	if err := json.Unmarshal([]byte(text.String()), &out); err != nil {
		return editor.Answer{}, editor.ErrModel
	}
	result := editor.Answer{Reply: out.Reply}
	if out.Document != nil {
		result.Document = *out.Document
	}
	return result, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
