package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/aretedu/mneme/kit/ai"
)

const (
	DefaultModel     = "claude-haiku-5-5"
	DefaultMaxTokens = 4096
	DefaultMaxSteps  = 8
)

type Config struct {
	APIKey  string
	Model   string
	Effort  string
	BaseURL string
	Timeout time.Duration
	Retries int
}

type Client struct {
	cfg    Config
	client anthropic.Client
}

var _ ai.Agent = (*Client)(nil)

func New(cfg Config) *Client {
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}

	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithHTTPClient(&http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}),
		option.WithMaxRetries(cfg.Retries),
	}
	if cfg.Timeout > 0 {
		opts = append(opts, option.WithRequestTimeout(cfg.Timeout))
	}

	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}

	return &Client{cfg: cfg, client: anthropic.NewClient(opts...)}
}

func tools(in []ai.Tool) ([]anthropic.ToolUnionParam, error) {
	out := make([]anthropic.ToolUnionParam, 0, len(in))
	for _, t := range in {
		var schema struct {
			Properties any      `json:"properties"`
			Required   []string `json:"required"`
		}
		if err := json.Unmarshal(t.Schema, &schema); err != nil {
			return nil, fmt.Errorf("%w: tool %q schema: %w", ai.ErrRequest, t.Name, err)
		}

		tool := anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties:  schema.Properties,
				Required:    schema.Required,
				ExtraFields: map[string]any{"additionalProperties": false},
			},
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: &tool})
	}

	return out, nil
}

func history(turns []ai.Turn) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(turns))
	for _, t := range turns {
		if t.Role == ai.RoleAssistant {
			out = append(out, anthropic.NewAssistantMessage(anthropic.NewTextBlock(t.Text)))
			continue
		}

		out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(t.Text)))
	}

	return out
}

func classify(err error) error {
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusTooManyRequests, http.StatusServiceUnavailable, 529:
			return ai.ErrBusy
		case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity:
			return fmt.Errorf("%w: %w", ai.ErrRequest, err)
		}
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return ai.ErrBusy
	}

	return fmt.Errorf("call claude: %w", err)
}

func (c *Client) Run(ctx context.Context, t ai.Task) (ai.Outcome, error) {
	toolParams, err := tools(t.Tools)
	if err != nil {
		return ai.Outcome{}, err
	}

	if len(t.Tools) > 0 && t.Handle == nil {
		return ai.Outcome{}, fmt.Errorf("%w: tools without a handler", ai.ErrRequest)
	}

	maxSteps, maxTokens := t.MaxSteps, t.MaxTokens
	if maxSteps <= 0 {
		maxSteps = DefaultMaxSteps
	}

	if maxTokens <= 0 {
		maxTokens = DefaultMaxTokens
	}

	params := anthropic.MessageNewParams{
		Model:     c.cfg.Model,
		MaxTokens: int64(maxTokens),
		System: []anthropic.TextBlockParam{
			{Text: t.System, CacheControl: anthropic.NewCacheControlEphemeralParam()},
		},
		Messages:     history(t.Turns),
		Tools:        toolParams,
		CacheControl: anthropic.NewCacheControlEphemeralParam(),
	}
	if c.cfg.Effort != "" {
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(c.cfg.Effort)}
	}

	out := ai.Outcome{Model: c.cfg.Model}
	for {
		resp, err := c.client.Messages.New(ctx, params)
		if err != nil {
			return out, classify(err)
		}

		out.Steps++
		out.Model = resp.Model
		out.Usage.InputTokens += int(resp.Usage.InputTokens)
		out.Usage.CacheReadTokens += int(resp.Usage.CacheReadInputTokens)
		out.Usage.CacheWriteTokens += int(resp.Usage.CacheCreationInputTokens)
		out.Usage.OutputTokens += int(resp.Usage.OutputTokens)
		params.Messages = append(params.Messages, resp.ToParam())

		var (
			text  string
			calls []anthropic.ToolUseBlock
		)

		for _, block := range resp.Content {
			switch v := block.AsAny().(type) {
			case anthropic.TextBlock:
				text += v.Text
			case anthropic.ToolUseBlock:
				calls = append(calls, v)
			}
		}

		switch resp.StopReason {
		case anthropic.StopReasonRefusal:
			out.Stopped = ai.StopRefused
			return out, nil
		case anthropic.StopReasonMaxTokens:
			out.Text = text
			out.Stopped = ai.StopTokenLimit

			return out, nil
		case anthropic.StopReasonToolUse:
		default:
			out.Text = text
			out.Stopped = ai.StopDone

			return out, nil
		}

		if len(calls) == 0 {
			return out, fmt.Errorf("%w: tool_use stop without tool calls", ai.ErrUnusable)
		}

		if out.Steps >= maxSteps {
			out.Text = text
			out.Stopped = ai.StopStepLimit

			return out, nil
		}

		results := make([]anthropic.ContentBlockParamUnion, 0, len(calls))
		for _, call := range calls {
			tc := ai.ToolCall{ID: call.ID, Name: call.Name, Input: json.RawMessage(call.JSON.Input.Raw())}
			out.Calls = append(out.Calls, tc)
			r := t.Handle(ctx, tc)
			results = append(results, anthropic.NewToolResultBlock(call.ID, r.Content, r.IsError))
		}

		params.Messages = append(params.Messages, anthropic.NewUserMessage(results...))
	}
}

var _ ai.Generator = (*Client)(nil)

func jsonSchema(s ai.Schema) map[string]any {
	out := map[string]any{"type": s.Type}
	if s.Nullable {
		out["type"] = []string{s.Type, "null"}
	}

	if s.Type == "object" {
		props := map[string]any{}
		for name, p := range s.Properties {
			props[name] = jsonSchema(p)
		}

		out["properties"] = props
		out["additionalProperties"] = false

		required := s.Required
		if required == nil {
			required = []string{}
		}

		out["required"] = required
	}

	return out
}

func (c *Client) Generate(ctx context.Context, p ai.Prompt) (ai.Generated, error) {
	maxTokens := p.MaxTokens
	if maxTokens <= 0 {
		maxTokens = DefaultMaxTokens
	}

	params := anthropic.MessageNewParams{
		Model:     c.cfg.Model,
		MaxTokens: int64(maxTokens),
		System: []anthropic.TextBlockParam{
			{Text: p.System, CacheControl: anthropic.NewCacheControlEphemeralParam()},
		},
		Messages: history(p.Turns),
	}
	if c.cfg.Effort != "" {
		params.OutputConfig.Effort = anthropic.OutputConfigEffort(c.cfg.Effort)
	}

	if p.Schema != nil {
		params.OutputConfig.Format = anthropic.JSONOutputFormatParam{Schema: jsonSchema(*p.Schema)}
	}

	stream := c.client.Messages.NewStreaming(ctx, params)
	defer stream.Close()

	var msg anthropic.Message
	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return ai.Generated{}, fmt.Errorf("%w: %w", ai.ErrUnusable, err)
		}
	}

	if err := stream.Err(); err != nil {
		return ai.Generated{}, classify(err)
	}

	out := ai.Generated{Model: msg.Model, Usage: ai.Usage{
		InputTokens:      int(msg.Usage.InputTokens),
		CacheReadTokens:  int(msg.Usage.CacheReadInputTokens),
		CacheWriteTokens: int(msg.Usage.CacheCreationInputTokens),
		OutputTokens:     int(msg.Usage.OutputTokens),
	}}
	for _, block := range msg.Content {
		if v, ok := block.AsAny().(anthropic.TextBlock); ok {
			out.Text += v.Text
		}
	}

	switch msg.StopReason {
	case anthropic.StopReasonRefusal:
		return out, ai.ErrRefused
	case anthropic.StopReasonMaxTokens:
		out.Truncated = true
	default:
	}

	if !out.Truncated && out.Text == "" {
		return out, fmt.Errorf("%w: empty answer", ai.ErrUnusable)
	}

	return out, nil
}
