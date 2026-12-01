package domain

import (
	"errors"
	"slices"
	"time"
	"uuid"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrDisabled   = errors.New("the assistant is not configured on this server")
	ErrDailyLimit = errors.New("daily limit reached")
	ErrBusy       = errors.New("the assistant is busy")
	ErrForbidden  = errors.New("forbidden")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Route string

const (
	RouteUIBug           Route = "ui_bug"
	RouteBusinessBlocked Route = "business_blocked"
	RouteEdgeCase        Route = "edge_case"
	RouteRequest         Route = "request"
	RouteNoise           Route = "noise"
)

var Routes = []Route{RouteUIBug, RouteBusinessBlocked, RouteEdgeCase, RouteRequest, RouteNoise}

func (r Route) Valid() bool {
	return slices.Contains(Routes, r)
}

type Tone string

const (
	ToneNeutral    Tone = "neutral"
	ToneFrustrated Tone = "frustrated"
	ToneAngry      Tone = "angry"
	ToneSarcastic  Tone = "sarcastic"
	ToneJoking     Tone = "joking"
	ToneAbusive    Tone = "abusive"
)

var Tones = []Tone{ToneNeutral, ToneFrustrated, ToneAngry, ToneSarcastic, ToneJoking, ToneAbusive}

func (t Tone) Heated() bool {
	switch t {
	case ToneFrustrated, ToneAngry, ToneSarcastic, ToneAbusive:
		return true
	}
	return false
}

type Scores struct {
	Classifier string
	Model      string
	Route      map[Route]float64
	Tone       Tone
	ToneProbs  map[Tone]float64
	AboutMneme float64
	HasTarget  float64
	Latency    time.Duration
}

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Awaiting string

const (
	AwaitingNothing Awaiting = ""
	AwaitingClarify Awaiting = "clarify"
)

type Conversation struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Awaiting    Awaiting
	PendingText string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Message struct {
	ID             uuid.UUID
	ConversationID uuid.UUID
	UserID         uuid.UUID
	Role           Role
	Text           string
	CreatedAt      time.Time
}

type Classification struct {
	MessageID uuid.UUID
	UserID    uuid.UUID
	Scores    Scores
	Decision  Decision
	CreatedAt time.Time
}

type ReportKind string

const (
	ReportUIBug      ReportKind = "ui_bug"
	ReportEdgeCase   ReportKind = "edge_case"
	ReportFailedTask ReportKind = "failed_task"
)

type ReportStatus string

const (
	StatusNew     ReportStatus = "new"
	StatusSeen    ReportStatus = "seen"
	StatusFixed   ReportStatus = "fixed"
	StatusWontFix ReportStatus = "wontfix"
)

func (s ReportStatus) Valid() bool {
	switch s {
	case StatusNew, StatusSeen, StatusFixed, StatusWontFix:
		return true
	}
	return false
}

type ClientError struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	At     string `json:"at"`
}

type Page struct {
	Route  string `json:"route,omitempty"`
	DeckID string `json:"deckId,omitempty"`
}

type ReportContext struct {
	Route        Route             `json:"route"`
	Tone         Tone              `json:"tone"`
	Scores       map[Route]float64 `json:"scores,omitempty"`
	AboutMneme   float64           `json:"aboutMneme"`
	HasTarget    float64           `json:"hasTarget"`
	Uncertain    bool              `json:"uncertain,omitempty"`
	Page         Page              `json:"page"`
	ClientErrors []ClientError     `json:"clientErrors,omitempty"`
	UserAgent    string            `json:"userAgent,omitempty"`
	AppVersion   string            `json:"appVersion,omitempty"`
	ToolErrors   []string          `json:"toolErrors,omitempty"`
	Messages     []string          `json:"messages,omitempty"`
}

type Report struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	ConversationID *uuid.UUID
	Kind           ReportKind
	Status         ReportStatus
	Title          string
	Summary        string
	Context        ReportContext
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ActionKind string

const (
	ActionDeleteCards ActionKind = "delete_cards"
	ActionDeleteDeck  ActionKind = "delete_deck"
)

type PendingAction struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	ConversationID uuid.UUID
	Kind           ActionKind
	DeckID         string
	DeckName       string
	CardIDs        []string
	Questions      []string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}
