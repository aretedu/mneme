package ai

import (
	"context"
	"encoding/json"
	"errors"
)

var (
	ErrBusy     = errors.New("ai: the provider is busy or rate limited")
	ErrRefused  = errors.New("ai: the provider refused the request")
	ErrUnusable = errors.New("ai: the provider returned an unusable answer")
	ErrRequest  = errors.New("ai: the provider rejected the request")
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Turn struct {
	Role Role
	Text string
}

type QuestionKind string

const (
	Choice QuestionKind = "choice"
	YesNo  QuestionKind = "yes_no"
	Score  QuestionKind = "score"
)

type Option struct {
	Name     string
	What     string
	NotFor   string
	Examples []string
}

type Question struct {
	Name         string
	Kind         QuestionKind
	Instructions string
	Options      []Option
	Yes          string
	No           string
	Levels       []string
}

type Classification struct {
	State     any
	Questions []Question
}

type Answer struct {
	Choice        string
	Probabilities map[string]float64
	Confidence    float64
	Yes           float64
	Score         float64
	Levels        []float64
}

type Verdict struct {
	Model       string
	Answers     map[string]Answer
	InputTokens int
}

type Classifier interface {
	Classify(ctx context.Context, c Classification) (Verdict, error)
}

type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage
}

type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type ToolResult struct {
	Content string
	IsError bool
}

type ToolHandler func(ctx context.Context, call ToolCall) ToolResult

type Task struct {
	System    string
	Turns     []Turn
	Tools     []Tool
	Handle    ToolHandler
	MaxSteps  int
	MaxTokens int
}

type StopReason string

const (
	StopDone       StopReason = "done"
	StopStepLimit  StopReason = "step_limit"
	StopTokenLimit StopReason = "token_limit"
	StopRefused    StopReason = "refused"
)

type Usage struct {
	InputTokens      int
	CacheReadTokens  int
	CacheWriteTokens int
	OutputTokens     int
}

type Outcome struct {
	Model   string
	Text    string
	Calls   []ToolCall
	Steps   int
	Stopped StopReason
	Usage   Usage
}

type Agent interface {
	Run(ctx context.Context, t Task) (Outcome, error)
}

type Schema struct {
	Type       string
	Properties map[string]Schema
	Required   []string
	Nullable   bool
}

type Prompt struct {
	System      string
	Turns       []Turn
	Schema      *Schema
	MaxTokens   int
	Temperature float64
}

type Generated struct {
	Model     string
	Text      string
	Truncated bool
	Usage     Usage
}

type Generator interface {
	Generate(ctx context.Context, p Prompt) (Generated, error)
}
