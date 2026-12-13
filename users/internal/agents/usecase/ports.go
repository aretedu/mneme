package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-users/internal/agents/domain"
)

type Repository interface {
	InsertClient(ctx context.Context, client domain.Client) error
	GetClient(ctx context.Context, id string) (domain.Client, error)
	DeleteStaleClients(ctx context.Context, before time.Time) error

	InsertRequest(ctx context.Context, request domain.Request) error
	GetRequest(ctx context.Context, id string, now time.Time) (domain.Request, error)
	TakeRequest(ctx context.Context, id string, now time.Time) (domain.Request, error)

	InsertCode(ctx context.Context, code domain.Code) error
	TakeCode(ctx context.Context, hash []byte) (domain.Code, error)

	InsertToken(ctx context.Context, token domain.Token) error
	FindByAccess(ctx context.Context, hash []byte) (domain.Token, error)
	FindByRefresh(ctx context.Context, hash []byte) (domain.Token, error)
	RotateToken(ctx context.Context, id uuid.UUID, oldRefresh []byte, token domain.Token) error
	TouchToken(ctx context.Context, id uuid.UUID, at time.Time) error
	ListTokens(ctx context.Context, userID uuid.UUID) ([]domain.Token, error)
	CountPersonal(ctx context.Context, userID uuid.UUID) (int, error)
	DeleteToken(ctx context.Context, userID, id uuid.UUID) error
	RevokeByHash(ctx context.Context, hash []byte) error

	DeleteExpired(ctx context.Context, now time.Time) error
	DeleteUserData(ctx context.Context, userID uuid.UUID) error
}

type Settings struct {
	Issuer          string
	Resource        string
	RequestTTL      time.Duration
	CodeTTL         time.Duration
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	TouchEvery      time.Duration
	StaleClientsTTL time.Duration
	MaxPersonal     int
}

type Clock func() time.Time

type Secrets func() string

type AuthorizeParams struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	Scope               string
	Resource            string
}

type Pending struct {
	ID           string
	ClientName   string
	RedirectHost string
	Scope        domain.Scope
	ExpiresAt    time.Time
}

type TokenRequest struct {
	GrantType    string
	Code         string
	RedirectURI  string
	ClientID     string
	CodeVerifier string
	RefreshToken string
	Resource     string
}

type Issued struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
	Scope        domain.Scope
}

type CreatedToken struct {
	Secret string
	Token  domain.Token
}
