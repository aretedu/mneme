package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-users/internal/agents/domain"
	"github.com/aretedu/mneme-users/internal/agents/usecase"
)

type OAuth interface {
	Register(ctx context.Context, name string, redirectURIs []string) (domain.Client, error)
	Authorize(ctx context.Context, p usecase.AuthorizeParams) (string, error)
	Exchange(ctx context.Context, req usecase.TokenRequest) (usecase.Issued, error)
	Revoke(ctx context.Context, secret string) error
	Verify(ctx context.Context, bearer string) (domain.Principal, error)
}

type Options struct {
	Issuer      string
	Resource    string
	UserHeader  string
	ScopeHeader string
	TokenHeader string
	MaxBody     int64
}

type OAuthHandler struct {
	oauth   OAuth
	opts    Options
	limiter *Limiter
}

func NewOAuthHandler(oauth OAuth, opts Options, limit *Limiter) *OAuthHandler {
	opts.Issuer = strings.TrimRight(opts.Issuer, "/")
	return &OAuthHandler{oauth: oauth, opts: opts, limiter: limit}
}

func (h *OAuthHandler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /.well-known/oauth-authorization-server", cors(http.HandlerFunc(h.serverMetadata)))
	mux.Handle("GET /.well-known/oauth-authorization-server/{rest...}", cors(http.HandlerFunc(h.serverMetadata)))
	mux.Handle("GET /.well-known/oauth-protected-resource", cors(http.HandlerFunc(h.resourceMetadata)))
	mux.Handle("GET /.well-known/oauth-protected-resource/{rest...}", cors(http.HandlerFunc(h.resourceMetadata)))
	mux.Handle("OPTIONS /.well-known/{rest...}", cors(http.HandlerFunc(preflight)))
	mux.Handle("POST /oauth/register", cors(h.limited(http.HandlerFunc(h.register))))
	mux.Handle("OPTIONS /oauth/register", cors(http.HandlerFunc(preflight)))
	mux.Handle("GET /oauth/authorize", http.HandlerFunc(h.authorize))
	mux.Handle("POST /oauth/token", cors(h.limited(http.HandlerFunc(h.token))))
	mux.Handle("OPTIONS /oauth/token", cors(http.HandlerFunc(preflight)))
	mux.Handle("POST /oauth/revoke", cors(h.limited(http.HandlerFunc(h.revoke))))
	mux.Handle("OPTIONS /oauth/revoke", cors(http.HandlerFunc(preflight)))
	mux.Handle("GET /auth/agent", http.HandlerFunc(h.verify))
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", "*")
		header.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, MCP-Protocol-Version")
		header.Set("Access-Control-Max-Age", "600")
		next.ServeHTTP(w, r)
	})
}

func preflight(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *OAuthHandler) limited(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.limiter.Allow(clientIP(r)) {
			w.Header().Set("Retry-After", "60")
			writeOAuthError(w, http.StatusTooManyRequests, &usecase.OAuthError{
				Code: "slow_down", Description: "too many requests, try again in a minute",
			})

			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		return strings.TrimSpace(first)
	}

	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}

	return host
}

type serverMetadata struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	RegistrationEndpoint              string   `json:"registration_endpoint"`
	RevocationEndpoint                string   `json:"revocation_endpoint"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	GrantTypesSupported               []string `json:"grant_types_supported"`
	CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	RevocationEndpointAuthMethods     []string `json:"revocation_endpoint_auth_methods_supported"`
	ScopesSupported                   []string `json:"scopes_supported"`
	IssParameterSupported             bool     `json:"authorization_response_iss_parameter_supported"`
	ServiceDocumentation              string   `json:"service_documentation"`
}

func (h *OAuthHandler) serverMetadata(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_ = httpx.WriteJSON(w, http.StatusOK, serverMetadata{
		Issuer:                            h.opts.Issuer,
		AuthorizationEndpoint:             h.opts.Issuer + "/oauth/authorize",
		TokenEndpoint:                     h.opts.Issuer + "/oauth/token",
		RegistrationEndpoint:              h.opts.Issuer + "/oauth/register",
		RevocationEndpoint:                h.opts.Issuer + "/oauth/revoke",
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		TokenEndpointAuthMethodsSupported: []string{"none"},
		RevocationEndpointAuthMethods:     []string{"none"},
		ScopesSupported:                   []string{domain.OAuthRead, domain.OAuthWrite},
		IssParameterSupported:             true,
		ServiceDocumentation:              h.opts.Issuer + "/skill/SKILL.md",
	})
}

type resourceMetadata struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers"`
	ScopesSupported        []string `json:"scopes_supported"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
	ResourceName           string   `json:"resource_name"`
	ResourceDocumentation  string   `json:"resource_documentation"`
}

func (h *OAuthHandler) resourceMetadata(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_ = httpx.WriteJSON(w, http.StatusOK, resourceMetadata{
		Resource:               h.opts.Resource,
		AuthorizationServers:   []string{h.opts.Issuer},
		ScopesSupported:        []string{domain.OAuthRead, domain.OAuthWrite},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "mneme",
		ResourceDocumentation:  h.opts.Issuer + "/skill/SKILL.md",
	})
}

type registerRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
	ClientURI               string   `json:"client_uri"`
	LogoURI                 string   `json:"logo_uri"`
	SoftwareID              string   `json:"software_id"`
	SoftwareVersion         string   `json:"software_version"`
}

type registerResponse struct {
	ClientID                string   `json:"client_id"`
	ClientIDIssuedAt        int64    `json:"client_id_issued_at"`
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
}

func (h *OAuthHandler) register(w http.ResponseWriter, r *http.Request) {
	req, err := httpx.DecodeJSON[registerRequest](w, r, h.opts.MaxBody)
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, &usecase.OAuthError{
			Code: "invalid_client_metadata", Description: "the body must be a JSON client registration",
		})

		return
	}

	for _, grant := range req.GrantTypes {
		if grant != "authorization_code" && grant != "refresh_token" {
			writeOAuthError(w, http.StatusBadRequest, &usecase.OAuthError{
				Code:        "invalid_client_metadata",
				Description: "only authorization_code and refresh_token grants are supported",
			})

			return
		}
	}

	client, err := h.oauth.Register(r.Context(), req.ClientName, req.RedirectURIs)
	if oauthErr, ok := errors.AsType[*usecase.OAuthError](err); ok {
		writeOAuthError(w, http.StatusBadRequest, oauthErr)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "client registration failed", "err", err)
		writeOAuthError(w, http.StatusInternalServerError, &usecase.OAuthError{
			Code: "server_error", Description: "registration failed",
		})

		return
	}

	w.Header().Set("Cache-Control", "no-store")
	_ = httpx.WriteJSON(w, http.StatusCreated, registerResponse{
		ClientID:                client.ID,
		ClientIDIssuedAt:        client.CreatedAt.Unix(),
		ClientName:              client.Name,
		RedirectURIs:            client.RedirectURIs,
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: "none",
		Scope:                   domain.OAuthRead + " " + domain.OAuthWrite,
	})
}

func (h *OAuthHandler) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	id, err := h.oauth.Authorize(r.Context(), usecase.AuthorizeParams{
		ResponseType:        q.Get("response_type"),
		ClientID:            q.Get("client_id"),
		RedirectURI:         q.Get("redirect_uri"),
		State:               q.Get("state"),
		CodeChallenge:       q.Get("code_challenge"),
		CodeChallengeMethod: q.Get("code_challenge_method"),
		Scope:               q.Get("scope"),
		Resource:            q.Get("resource"),
	})
	if redirect, ok := errors.AsType[*usecase.RedirectError](err); ok {
		http.Redirect(w, r, redirect.Location(h.opts.Issuer), http.StatusFound)
		return
	}

	if oauthErr, ok := errors.AsType[*usecase.OAuthError](err); ok {
		query := url.Values{"error": {oauthErr.Code}, "error_description": {oauthErr.Description}}.Encode()
		http.Redirect(w, r, h.opts.Issuer+"/connect?"+query, http.StatusFound)

		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "authorization request failed", "err", err)
		http.Redirect(w, r, h.opts.Issuer+"/connect?error=server_error", http.StatusFound)

		return
	}

	http.Redirect(w, r, h.opts.Issuer+"/connect/"+url.PathEscape(id), http.StatusFound)
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

func (h *OAuthHandler) token(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	r.Body = http.MaxBytesReader(w, r.Body, h.opts.MaxBody)
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, &usecase.OAuthError{
			Code: "invalid_request", Description: "the body must be application/x-www-form-urlencoded",
		})

		return
	}

	form := r.PostForm

	issued, err := h.oauth.Exchange(r.Context(), usecase.TokenRequest{
		GrantType:    form.Get("grant_type"),
		Code:         form.Get("code"),
		RedirectURI:  form.Get("redirect_uri"),
		ClientID:     form.Get("client_id"),
		CodeVerifier: form.Get("code_verifier"),
		RefreshToken: form.Get("refresh_token"),
		Resource:     form.Get("resource"),
	})
	if oauthErr, ok := errors.AsType[*usecase.OAuthError](err); ok {
		writeOAuthError(w, http.StatusBadRequest, oauthErr)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "token exchange failed", "err", err)
		writeOAuthError(w, http.StatusInternalServerError, &usecase.OAuthError{
			Code: "server_error", Description: "token exchange failed",
		})

		return
	}

	_ = httpx.WriteJSON(w, http.StatusOK, tokenResponse{
		AccessToken:  issued.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    issued.ExpiresIn,
		RefreshToken: issued.RefreshToken,
		Scope:        issued.Scope.OAuth(),
	})
}

func (h *OAuthHandler) revoke(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.opts.MaxBody)
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, &usecase.OAuthError{
			Code: "invalid_request", Description: "the body must be application/x-www-form-urlencoded",
		})

		return
	}

	if err := h.oauth.Revoke(r.Context(), r.PostForm.Get("token")); err != nil {
		slog.ErrorContext(r.Context(), "token revocation failed", "err", err)
		writeOAuthError(w, http.StatusInternalServerError, &usecase.OAuthError{
			Code: "server_error", Description: "revocation failed",
		})

		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *OAuthHandler) verify(w http.ResponseWriter, r *http.Request) {
	bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	bearer = strings.TrimSpace(bearer)

	challenge := `Bearer resource_metadata="` + h.opts.Issuer + `/.well-known/oauth-protected-resource"`
	if !ok || bearer == "" {
		w.Header().Set("WWW-Authenticate", challenge)
		writeOAuthError(w, http.StatusUnauthorized, &usecase.OAuthError{
			Code: "invalid_token", Description: "an access token is required",
		})

		return
	}

	principal, err := h.oauth.Verify(r.Context(), bearer)
	if errors.Is(err, domain.ErrUnauthorized) {
		w.Header().Set("WWW-Authenticate", challenge+`, error="invalid_token"`)
		writeOAuthError(w, http.StatusUnauthorized, &usecase.OAuthError{
			Code: "invalid_token", Description: domain.ErrUnauthorized.Error(),
		})

		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "agent token check failed", "err", err)
		writeOAuthError(w, http.StatusInternalServerError, &usecase.OAuthError{
			Code: "server_error", Description: "token check failed",
		})

		return
	}

	w.Header().Set(h.opts.UserHeader, principal.UserID.String())
	w.Header().Set(h.opts.ScopeHeader, string(principal.Scope))
	w.Header().Set(h.opts.TokenHeader, principal.TokenID.String())
	w.WriteHeader(http.StatusNoContent)
}

type oauthErrorBody struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
}

func writeOAuthError(w http.ResponseWriter, status int, err *usecase.OAuthError) {
	if err.Code == "invalid_client" && status == http.StatusBadRequest {
		status = http.StatusUnauthorized
	}

	w.Header().Set("Cache-Control", "no-store")
	_ = httpx.WriteJSON(w, status, oauthErrorBody{Error: err.Code, ErrorDescription: err.Description})
}
