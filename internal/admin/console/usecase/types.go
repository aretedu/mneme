package usecase

import "time"

type Identity struct {
	Provider     string     `json:"provider"`
	Subject      string     `json:"subject"`
	Email        string     `json:"email"`
	CreatedAt    *time.Time `json:"createdAt"`
	LastSignInAt *time.Time `json:"lastSignInAt"`
}

type Account struct {
	ID             string     `json:"id"`
	DisplayName    string     `json:"displayName"`
	AvatarURL      string     `json:"avatarUrl"`
	Role           string     `json:"role"`
	CreatedAt      *time.Time `json:"createdAt"`
	UpdatedAt      *time.Time `json:"updatedAt"`
	BlockedAt      *time.Time `json:"blockedAt"`
	BlockedReason  string     `json:"blockedReason"`
	Identities     []Identity `json:"identities"`
	LastSeenAt     *time.Time `json:"lastSeenAt"`
	ActiveSessions int        `json:"activeSessions"`
	AgentTokens    int        `json:"agentTokens"`
}

type AccountList struct {
	Accounts []Account `json:"accounts"`
	Total    int64     `json:"total"`
}

type Plans struct {
	Plans map[string]string `json:"plans"`
}

type Session struct {
	ID         string     `json:"id"`
	CreatedAt  *time.Time `json:"createdAt"`
	LastSeenAt *time.Time `json:"lastSeenAt"`
	ExpiresAt  *time.Time `json:"expiresAt"`
}

type Sessions struct {
	Sessions []Session `json:"sessions"`
}

type AgentToken struct {
	ID               string     `json:"id"`
	Kind             string     `json:"kind"`
	Name             string     `json:"name"`
	ClientID         string     `json:"clientId"`
	ClientName       string     `json:"clientName"`
	Scope            string     `json:"scope"`
	Prefix           string     `json:"prefix"`
	AccessExpiresAt  *time.Time `json:"accessExpiresAt"`
	RefreshExpiresAt *time.Time `json:"refreshExpiresAt"`
	CreatedAt        *time.Time `json:"createdAt"`
	LastUsedAt       *time.Time `json:"lastUsedAt"`
}

type AgentTokens struct {
	Tokens []AgentToken `json:"tokens"`
}

type Blocked struct {
	SessionsRevoked int64 `json:"sessionsRevoked"`
	TokensRevoked   int64 `json:"tokensRevoked"`
}

type Revoked struct {
	Revoked int64 `json:"revoked"`
}

type DayCount struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

type LibrarySummary struct {
	Folders          int64      `json:"folders"`
	Decks            int64      `json:"decks"`
	Cards            int64      `json:"cards"`
	PublicDecks      int64      `json:"publicDecks"`
	SharedDecks      int64      `json:"sharedDecks"`
	ReviewsTotal     int64      `json:"reviewsTotal"`
	LastReviewAt     *time.Time `json:"lastReviewAt"`
	DailyReviews     []DayCount `json:"dailyReviews"`
	InstalledPlugins []string   `json:"installedPlugins"`
}

type Folder struct {
	ID        string     `json:"id"`
	ParentID  string     `json:"parentId"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

type Folders struct {
	Folders []Folder `json:"folders"`
}

type Deck struct {
	ID             string     `json:"id"`
	FolderID       string     `json:"folderId"`
	Name           string     `json:"name"`
	Description    string     `json:"description"`
	Visibility     string     `json:"visibility"`
	AILocked       bool       `json:"aiLocked"`
	Cards          int64      `json:"cards"`
	OriginDeckID   string     `json:"originDeckId"`
	OriginAuthorID string     `json:"originAuthorId"`
	Copies         int64      `json:"copies"`
	PublishedAt    *time.Time `json:"publishedAt"`
	CreatedAt      *time.Time `json:"createdAt"`
	UpdatedAt      *time.Time `json:"updatedAt"`
	Algorithm      string     `json:"algorithm"`
}

type Decks struct {
	Decks []Deck `json:"decks"`
}

type ReviewState struct {
	DueAt        *time.Time `json:"dueAt"`
	ReviewedAt   *time.Time `json:"reviewedAt"`
	Reviews      int        `json:"reviews"`
	Lapses       int        `json:"lapses"`
	Streak       int        `json:"streak"`
	IntervalDays int        `json:"intervalDays"`
	RetiredAt    *time.Time `json:"retiredAt"`
}

type Card struct {
	ID          string       `json:"id"`
	FrontJSON   string       `json:"frontJson"`
	BackJSON    string       `json:"backJson"`
	ImageFileID string       `json:"imageFileId"`
	CreatedAt   *time.Time   `json:"createdAt"`
	UpdatedAt   *time.Time   `json:"updatedAt"`
	Review      *ReviewState `json:"review"`
}

type DeckCards struct {
	Deck  *Deck  `json:"deck"`
	Cards []Card `json:"cards"`
}

type ReviewEntry struct {
	ID           string     `json:"id"`
	CardID       string     `json:"cardId"`
	Grade        int        `json:"grade"`
	WasNew       bool       `json:"wasNew"`
	IntervalDays int        `json:"intervalDays"`
	Algorithm    string     `json:"algorithm"`
	ReviewedAt   *time.Time `json:"reviewedAt"`
}

type ReviewLog struct {
	Entries []ReviewEntry `json:"entries"`
}

type Storage struct {
	UsedBytes     int64 `json:"usedBytes"`
	FileCount     int64 `json:"fileCount"`
	QuotaBytes    int64 `json:"quotaBytes"`
	HasOverride   bool  `json:"hasOverride"`
	OverrideBytes int64 `json:"overrideBytes"`
}

type StoredFile struct {
	ID          string     `json:"id"`
	Service     string     `json:"service"`
	Name        string     `json:"name"`
	ContentType string     `json:"contentType"`
	SizeBytes   int64      `json:"sizeBytes"`
	CreatedAt   *time.Time `json:"createdAt"`
}

type StoredFiles struct {
	Files []StoredFile `json:"files"`
}

type Entitlements struct {
	Plan          string `json:"plan"`
	StorageBytes  int64  `json:"storageBytes"`
	AIDailyMicros int64  `json:"aiDailyMicros"`
}

type Subscription struct {
	Plan              string     `json:"plan"`
	Period            string     `json:"period"`
	Status            string     `json:"status"`
	PeriodStart       *time.Time `json:"periodStart"`
	PeriodEnd         *time.Time `json:"periodEnd"`
	CancelAtPeriodEnd bool       `json:"cancelAtPeriodEnd"`
	NextPlan          string     `json:"nextPlan"`
	NextPeriod        string     `json:"nextPeriod"`
	Retries           int        `json:"retries"`
	CreatedAt         *time.Time `json:"createdAt"`
}

type Payment struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Plan      string     `json:"plan"`
	Period    string     `json:"period"`
	Amount    int64      `json:"amount"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"`
	Provider  string     `json:"provider"`
	Failure   string     `json:"failure"`
	CreatedAt *time.Time `json:"createdAt"`
	SettledAt *time.Time `json:"settledAt"`
}

type Checkout struct {
	ID          string     `json:"id"`
	Plan        string     `json:"plan"`
	Period      string     `json:"period"`
	Amount      int64      `json:"amount"`
	Currency    string     `json:"currency"`
	Status      string     `json:"status"`
	Failure     string     `json:"failure"`
	CreatedAt   *time.Time `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
}

type BillingAccount struct {
	Plan          string        `json:"plan"`
	Entitlements  *Entitlements `json:"entitlements"`
	Subscription  *Subscription `json:"subscription"`
	PaymentMethod string        `json:"paymentMethod"`
	Payments      []Payment     `json:"payments"`
	Checkouts     []Checkout    `json:"checkouts"`
}

type AIDay struct {
	Day         string `json:"day"`
	SpentMicros int64  `json:"spentMicros"`
}

type AIUsage struct {
	Days             []AIDay `json:"days"`
	TodayMicros      int64   `json:"todayMicros"`
	DailyLimitMicros int64   `json:"dailyLimitMicros"`
	InputTokens30d   int64   `json:"inputTokens30d"`
	OutputTokens30d  int64   `json:"outputTokens30d"`
}

type AICall struct {
	ID           string     `json:"id"`
	At           *time.Time `json:"at"`
	Model        string     `json:"model"`
	Feature      string     `json:"feature"`
	InputTokens  int64      `json:"inputTokens"`
	OutputTokens int64      `json:"outputTokens"`
	Micros       int64      `json:"micros"`
}

type AICalls struct {
	Calls []AICall `json:"calls"`
}

type Conversation struct {
	ID        string     `json:"id"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
	Messages  int64      `json:"messages"`
}

type Conversations struct {
	Conversations []Conversation `json:"conversations"`
}

type ChatMessage struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	Role           string     `json:"role"`
	Text           string     `json:"text"`
	CreatedAt      *time.Time `json:"createdAt"`
	Route          string     `json:"route"`
}

type ChatMessages struct {
	Messages []ChatMessage `json:"messages"`
}

type Report struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	Kind           string     `json:"kind"`
	Status         string     `json:"status"`
	Title          string     `json:"title"`
	Summary        string     `json:"summary"`
	CreatedAt      *time.Time `json:"createdAt"`
}

type Reports struct {
	Reports []Report `json:"reports"`
}

type Event struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	At          time.Time `json:"at"`
	Service     string    `json:"service"`
	Kind        string    `json:"kind"`
	ActorType   string    `json:"actorType"`
	ActorID     string    `json:"actorId"`
	SubjectType string    `json:"subjectType"`
	SubjectID   string    `json:"subjectId"`
	DataJSON    string    `json:"dataJson"`
}

func Time(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}

	utc := t.UTC()

	return &utc
}

func OptionalTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	return Time(*t)
}
