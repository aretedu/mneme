package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/telemetry"
	"github.com/aretedu/mneme-users/internal/agents/domain"
)

const (
	instrumentation = "github.com/aretedu/mneme-users/internal/agents"
	personalPrefix  = "mneme_pat_"
	accessPrefix    = "mneme_at_"
	refreshPrefix   = "mneme_rt_"
	codePrefix      = "mneme_ac_"
	shownPrefix     = 14
)

var (
	issued = telemetry.Counter(
		instrumentation, "mneme.agents.tokens_issued", "{token}", "Agent tokens issued by kind and grant",
	)
	verified = telemetry.Counter(
		instrumentation, "mneme.agents.verifications", "{request}", "Agent token checks by outcome",
	)
)

type OAuthError struct {
	Code        string
	Description string
}

func (e *OAuthError) Error() string {
	return e.Code + ": " + e.Description
}

func oauthError(code, description string) *OAuthError {
	return &OAuthError{Code: code, Description: description}
}

type RedirectError struct {
	RedirectURI string
	State       string
	Err         *OAuthError
}

func (e *RedirectError) Error() string {
	return e.Err.Error()
}

func (e *RedirectError) Location(issuer string) string {
	return withQuery(e.RedirectURI, url.Values{
		"error": {e.Err.Code}, "error_description": {e.Err.Description}, "state": {e.State}, "iss": {issuer},
	})
}

type Service struct {
	repo     Repository
	now      Clock
	secret   Secrets
	settings Settings
	audit    audit.Recorder
}

func NewService(repo Repository, now Clock, secret Secrets, settings Settings) *Service {
	return &Service{repo: repo, now: now, secret: secret, settings: settings, audit: audit.Discard}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	s.audit = recorder
}

func (s *Service) ClientName(ctx context.Context, id string) (string, error) {
	client, err := s.repo.GetClient(ctx, id)
	if err != nil {
		return "", err
	}

	return client.Name, nil
}

func (s *Service) Settings() Settings {
	return s.settings
}

func (s *Service) Register(ctx context.Context, name string, redirectURIs []string) (domain.Client, error) {
	clean, err := domain.CleanName(name)
	if err != nil {
		clean = "MCP client"
	}

	if len(redirectURIs) == 0 || len(redirectURIs) > domain.MaxRedirectURIs {
		return domain.Client{}, oauthError(
			"invalid_redirect_uri", fmt.Sprintf("between 1 and %d redirect uris are required", domain.MaxRedirectURIs),
		)
	}

	for _, raw := range redirectURIs {
		if err := domain.ValidateRedirectURI(raw); err != nil {
			return domain.Client{}, oauthError("invalid_redirect_uri", err.Error())
		}
	}

	now := s.now()
	if err := s.repo.DeleteStaleClients(ctx, now.Add(-s.settings.StaleClientsTTL)); err != nil {
		slog.WarnContext(ctx, "stale oauth clients not removed", "err", err)
	}

	client := domain.Client{ID: "mcp_" + s.secret(), Name: clean, RedirectURIs: redirectURIs, CreatedAt: now}
	if err := s.repo.InsertClient(ctx, client); err != nil {
		return domain.Client{}, fmt.Errorf("register client: %w", err)
	}

	slog.InfoContext(ctx, "oauth client registered", "client_id", client.ID, "client_name", client.Name)

	return client, nil
}

func (s *Service) Authorize(ctx context.Context, p AuthorizeParams) (string, error) {
	client, err := s.repo.GetClient(ctx, p.ClientID)
	if errors.Is(err, domain.ErrNotFound) {
		return "", oauthError("invalid_client", "unknown client_id")
	}

	if err != nil {
		return "", fmt.Errorf("get client: %w", err)
	}

	if !domain.RedirectMatches(client.RedirectURIs, p.RedirectURI) {
		return "", oauthError("invalid_request", "redirect_uri is not registered for this client")
	}

	fail := func(code, description string) error {
		return &RedirectError{RedirectURI: p.RedirectURI, State: p.State, Err: oauthError(code, description)}
	}

	switch {
	case p.ResponseType != "code":
		return "", fail("unsupported_response_type", "only response_type=code is supported")
	case p.CodeChallengeMethod != "S256" || !domain.ValidChallenge(p.CodeChallenge):
		return "", fail("invalid_request", "PKCE with code_challenge_method=S256 is required")
	case len(p.State) > 1024:
		return "", fail("invalid_request", "state is too long")
	case p.Resource != "" && !s.resourceMatches(p.Resource):
		return "", fail("invalid_target", "unknown resource")
	}

	now := s.now()
	if err := s.repo.DeleteExpired(ctx, now); err != nil {
		slog.WarnContext(ctx, "expired oauth data not removed", "err", err)
	}

	request := domain.Request{
		ID:          s.secret(),
		ClientID:    client.ID,
		RedirectURI: p.RedirectURI,
		State:       p.State,
		Challenge:   p.CodeChallenge,
		Scope:       domain.ScopeFromOAuth(p.Scope),
		CreatedAt:   now,
		ExpiresAt:   now.Add(s.settings.RequestTTL),
	}
	if err := s.repo.InsertRequest(ctx, request); err != nil {
		return "", fmt.Errorf("save authorization request: %w", err)
	}

	return request.ID, nil
}

func (s *Service) Pending(ctx context.Context, id string) (Pending, error) {
	request, err := s.repo.GetRequest(ctx, id, s.now())
	if err != nil {
		return Pending{}, err
	}

	client, err := s.repo.GetClient(ctx, request.ClientID)
	if err != nil {
		return Pending{}, err
	}

	return Pending{
		ID: request.ID, ClientName: client.Name, RedirectHost: redirectHost(request.RedirectURI),
		Scope: request.Scope, ExpiresAt: request.ExpiresAt,
	}, nil
}

func (s *Service) Decide(
	ctx context.Context, userID uuid.UUID, id string, approve bool, scope domain.Scope,
) (string, error) {
	request, err := s.repo.TakeRequest(ctx, id, s.now())
	if err != nil {
		return "", err
	}

	if !approve {
		slog.InfoContext(ctx, "oauth access denied", "client_id", request.ClientID)
		denied := &RedirectError{
			RedirectURI: request.RedirectURI, State: request.State,
			Err: oauthError("access_denied", "the user denied access"),
		}

		return denied.Location(s.settings.Issuer), nil
	}

	if !request.Scope.Allows(scope) {
		scope = request.Scope
	}

	code := codePrefix + s.secret()

	err = s.repo.InsertCode(ctx, domain.Code{
		Hash:        domain.Hash(code),
		ClientID:    request.ClientID,
		UserID:      userID,
		RedirectURI: request.RedirectURI,
		Challenge:   request.Challenge,
		Scope:       scope,
		ExpiresAt:   s.now().Add(s.settings.CodeTTL),
	})
	if err != nil {
		return "", fmt.Errorf("save authorization code: %w", err)
	}

	slog.InfoContext(ctx, "oauth access granted", "client_id", request.ClientID, "scope", string(scope))
	s.audit.Record(ctx, userID, "oauth_authorized", audit.Subject{Type: "oauth_client", ID: request.ClientID},
		map[string]any{"scope": string(scope)})

	values := url.Values{"code": {code}, "iss": {s.settings.Issuer}}
	if request.State != "" {
		values.Set("state", request.State)
	}

	return withQuery(request.RedirectURI, values), nil
}

func (s *Service) Exchange(ctx context.Context, req TokenRequest) (Issued, error) {
	if req.Resource != "" && !s.resourceMatches(req.Resource) {
		return Issued{}, oauthError("invalid_target", "unknown resource")
	}

	switch req.GrantType {
	case "authorization_code":
		return s.exchangeCode(ctx, req)
	case "refresh_token":
		return s.refresh(ctx, req)
	}

	return Issued{}, oauthError("unsupported_grant_type", "grant_type must be authorization_code or refresh_token")
}

func (s *Service) exchangeCode(ctx context.Context, req TokenRequest) (Issued, error) {
	if req.Code == "" || req.CodeVerifier == "" || req.ClientID == "" {
		return Issued{}, oauthError("invalid_request", "code, code_verifier and client_id are required")
	}

	code, err := s.repo.TakeCode(ctx, domain.Hash(req.Code))
	if errors.Is(err, domain.ErrNotFound) {
		return Issued{}, oauthError("invalid_grant", "the authorization code is invalid or already used")
	}

	if err != nil {
		return Issued{}, fmt.Errorf("take code: %w", err)
	}

	now := s.now()
	switch {
	case !now.Before(code.ExpiresAt):
		return Issued{}, oauthError("invalid_grant", "the authorization code has expired")
	case code.ClientID != req.ClientID:
		return Issued{}, oauthError("invalid_grant", "the code was issued to another client")
	case code.RedirectURI != req.RedirectURI:
		return Issued{}, oauthError("invalid_grant", "redirect_uri does not match the authorization request")
	case !domain.VerifyPKCE(req.CodeVerifier, code.Challenge):
		return Issued{}, oauthError("invalid_grant", "code_verifier does not match the code challenge")
	}

	client, err := s.repo.GetClient(ctx, code.ClientID)
	if err != nil {
		return Issued{}, fmt.Errorf("get client: %w", err)
	}

	access, refresh := accessPrefix+s.secret(), refreshPrefix+s.secret()
	accessExpires, refreshExpires := now.Add(s.settings.AccessTTL), now.Add(s.settings.RefreshTTL)

	token := domain.Token{
		ID:               uuid.NewV7(),
		UserID:           code.UserID,
		Kind:             domain.OAuth,
		Name:             client.Name,
		ClientID:         client.ID,
		Scope:            code.Scope,
		Prefix:           access[:shownPrefix],
		AccessHash:       domain.Hash(access),
		AccessExpiresAt:  &accessExpires,
		RefreshHash:      domain.Hash(refresh),
		RefreshExpiresAt: &refreshExpires,
		CreatedAt:        now,
	}
	if err := s.repo.InsertToken(ctx, token); err != nil {
		return Issued{}, fmt.Errorf("save token: %w", err)
	}

	issued.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.kind", "oauth"), attribute.String("mneme.grant", "authorization_code"),
	))
	slog.InfoContext(ctx, "oauth token issued", "client_id", client.ID, "token_id", token.ID.String())
	s.audit.Record(ctx, code.UserID, "token_created", audit.Subject{Type: "agent_token", ID: token.ID.String()},
		map[string]any{"kind": "oauth", "name": token.Name, "scope": string(token.Scope)})

	return Issued{
		AccessToken: access, RefreshToken: refresh, ExpiresIn: int(s.settings.AccessTTL.Seconds()), Scope: token.Scope,
	}, nil
}

func (s *Service) refresh(ctx context.Context, req TokenRequest) (Issued, error) {
	if req.RefreshToken == "" || req.ClientID == "" {
		return Issued{}, oauthError("invalid_request", "refresh_token and client_id are required")
	}

	oldHash := domain.Hash(req.RefreshToken)

	token, err := s.repo.FindByRefresh(ctx, oldHash)
	if errors.Is(err, domain.ErrNotFound) {
		return Issued{}, oauthError("invalid_grant", "the refresh token is invalid or revoked")
	}

	if err != nil {
		return Issued{}, fmt.Errorf("find refresh token: %w", err)
	}

	now := s.now()

	if token.ClientID != req.ClientID {
		return Issued{}, oauthError("invalid_grant", "the refresh token was issued to another client")
	}

	if token.RefreshExpiresAt == nil || !now.Before(*token.RefreshExpiresAt) {
		return Issued{}, oauthError("invalid_grant", "the refresh token has expired")
	}

	access, refresh := accessPrefix+s.secret(), refreshPrefix+s.secret()
	accessExpires, refreshExpires := now.Add(s.settings.AccessTTL), now.Add(s.settings.RefreshTTL)
	token.Prefix = access[:shownPrefix]
	token.AccessHash, token.AccessExpiresAt = domain.Hash(access), &accessExpires

	token.RefreshHash, token.RefreshExpiresAt = domain.Hash(refresh), &refreshExpires
	if err := s.repo.RotateToken(ctx, token.ID, oldHash, token); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Issued{}, oauthError("invalid_grant", "the refresh token was already used")
		}

		return Issued{}, fmt.Errorf("rotate token: %w", err)
	}

	issued.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.kind", "oauth"), attribute.String("mneme.grant", "refresh_token"),
	))

	return Issued{
		AccessToken: access, RefreshToken: refresh, ExpiresIn: int(s.settings.AccessTTL.Seconds()), Scope: token.Scope,
	}, nil
}

func (s *Service) Revoke(ctx context.Context, secret string) error {
	if secret == "" {
		return nil
	}

	if err := s.repo.RevokeByHash(ctx, domain.Hash(secret)); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	return nil
}

func (s *Service) Verify(ctx context.Context, bearer string) (domain.Principal, error) {
	outcome := "ok"
	defer func() { verified.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.outcome", outcome))) }()

	if !strings.HasPrefix(bearer, personalPrefix) && !strings.HasPrefix(bearer, accessPrefix) {
		outcome = "malformed"
		return domain.Principal{}, domain.ErrUnauthorized
	}

	token, err := s.repo.FindByAccess(ctx, domain.Hash(bearer))
	if errors.Is(err, domain.ErrNotFound) {
		outcome = "unknown"
		return domain.Principal{}, domain.ErrUnauthorized
	}

	if err != nil {
		outcome = "error"
		return domain.Principal{}, fmt.Errorf("find token: %w", err)
	}

	now := s.now()
	if !token.AccessValid(now) {
		outcome = "expired"
		return domain.Principal{}, domain.ErrUnauthorized
	}

	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= s.settings.TouchEvery {
		if err := s.repo.TouchToken(ctx, token.ID, now); err != nil {
			slog.WarnContext(ctx, "agent token use not recorded", "token_id", token.ID.String(), "err", err)
		}
	}

	return domain.Principal{UserID: token.UserID, Scope: token.Scope, TokenID: token.ID}, nil
}

func (s *Service) CreatePersonal(
	ctx context.Context, userID uuid.UUID, name string, scope domain.Scope,
) (CreatedToken, error) {
	clean, err := domain.CleanName(name)
	if err != nil {
		return CreatedToken{}, err
	}

	count, err := s.repo.CountPersonal(ctx, userID)
	if err != nil {
		return CreatedToken{}, fmt.Errorf("count tokens: %w", err)
	}

	if count >= s.settings.MaxPersonal {
		return CreatedToken{}, domain.ErrTooMany
	}

	secret := personalPrefix + s.secret()

	token := domain.Token{
		ID:         uuid.NewV7(),
		UserID:     userID,
		Kind:       domain.Personal,
		Name:       clean,
		Scope:      scope,
		Prefix:     secret[:shownPrefix],
		AccessHash: domain.Hash(secret),
		CreatedAt:  s.now(),
	}
	if err := s.repo.InsertToken(ctx, token); err != nil {
		return CreatedToken{}, fmt.Errorf("save token: %w", err)
	}

	issued.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.kind", "personal"), attribute.String("mneme.grant", "manual"),
	))
	slog.InfoContext(ctx, "personal access token created", "token_id", token.ID.String(), "scope", string(scope))
	s.audit.Record(ctx, userID, "token_created", audit.Subject{Type: "agent_token", ID: token.ID.String()},
		map[string]any{"kind": "personal", "name": token.Name, "scope": string(scope)})

	return CreatedToken{Secret: secret, Token: token}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Token, error) {
	return s.repo.ListTokens(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.repo.DeleteToken(ctx, userID, id); err != nil {
		return err
	}

	slog.InfoContext(ctx, "agent token deleted", "token_id", id.String())
	s.audit.Record(ctx, userID, "token_revoked", audit.Subject{Type: "agent_token", ID: id.String()}, nil)

	return nil
}

func (s *Service) Forget(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.DeleteUserData(ctx, userID); err != nil {
		return fmt.Errorf("delete agent tokens: %w", err)
	}

	return nil
}

func (s *Service) resourceMatches(resource string) bool {
	trimmed := strings.TrimRight(resource, "/")

	resourceURL := strings.TrimRight(s.settings.Resource, "/")
	issuerURL := strings.TrimRight(s.settings.Issuer, "/")

	return trimmed == resourceURL || trimmed == issuerURL
}

func redirectHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	if u.Host != "" {
		return u.Scheme + "://" + u.Host
	}

	return u.Scheme + ":"
}

func withQuery(raw string, values url.Values) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	q := u.Query()

	for key, list := range values {
		for _, v := range list {
			if v != "" {
				q.Set(key, v)
			}
		}
	}

	u.RawQuery = q.Encode()

	return u.String()
}
