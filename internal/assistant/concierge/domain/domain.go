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
	RouteFeedback        Route = "feedback"
	RouteNoise           Route = "noise"
	RouteSmallTalk       Route = "small_talk"
)

var ClassifiedRoutes = []Route{RouteUIBug, RouteBusinessBlocked, RouteEdgeCase, RouteRequest, RouteFeedback, RouteNoise}

var Routes = append(append([]Route{}, ClassifiedRoutes...), RouteSmallTalk)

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
	default:
		return false
	}
}

type Social string

const (
	SocialGreeting     Social = "greeting"
	SocialThanks       Social = "thanks"
	SocialFarewell     Social = "farewell"
	SocialCapabilities Social = "capabilities"
	SocialIdentity     Social = "identity"
	SocialPraise       Social = "praise"
)

var Socials = []Social{SocialGreeting, SocialThanks, SocialFarewell, SocialCapabilities, SocialIdentity, SocialPraise}

type Answer string

const (
	AnswerApprove Answer = "approve"
	AnswerCancel  Answer = "cancel"
	AnswerOther   Answer = "other"
)

var Answers = []Answer{AnswerApprove, AnswerCancel, AnswerOther}

type Scores struct {
	Classifier string
	Model      string
	Route      map[Route]float64
	Tone       Tone
	ToneProbs  map[Tone]float64
	AboutMneme float64
	HasTarget  float64
	AsksAction float64
	AsksHow    float64
	Broken     float64
	Social     float64
	SocialKind Social
	Injection  float64
	InjectedBy string
	Severity   float64
	Confirm    map[Answer]float64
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
	AwaitingAnswer  Awaiting = "answer"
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

type ConversationSummary struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Messages  int
}

type LoggedMessage struct {
	Message

	Route Route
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
	ReportFeedback   ReportKind = "feedback"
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
	Severity     float64           `json:"severity"`
	DuplicateOf  *uuid.UUID        `json:"duplicateOf,omitempty"`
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

type Intent string

const (
	IntentListDecks   Intent = "list_decks"
	IntentReadDeck    Intent = "read_deck"
	IntentCreateDeck  Intent = "create_deck"
	IntentAddCards    Intent = "add_cards"
	IntentUpdateCards Intent = "update_cards"
	IntentDeleteCards Intent = "delete_cards"
	IntentDeleteDeck  Intent = "delete_deck"
	IntentOrganize    Intent = "organize"
	IntentMixed       Intent = "mixed"
)

var Intents = []Intent{
	IntentListDecks, IntentReadDeck, IntentCreateDeck, IntentAddCards, IntentUpdateCards,
	IntentDeleteCards, IntentDeleteDeck, IntentOrganize, IntentMixed,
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

type AskMode string

const (
	AskGuess    AskMode = "guess"
	AskBrief    AskMode = "brief"
	AskDetailed AskMode = "detailed"
)

var AskModes = []AskMode{AskGuess, AskBrief, AskDetailed}

func (m AskMode) Valid() bool {
	return m == AskGuess || m == AskBrief || m == AskDetailed
}
