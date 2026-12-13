## mneme-users

Users of the mneme platform: who you are (`accounts`), how you signed in
(`identity`) and which AI agents may act for you (`agents`). Shared Go code comes from [mneme-kit](../kit), gRPC contracts
from [mneme-contracts](../contracts); the stack runs from [mneme-infra](../infra).

## modules

- `accounts` — users (display name, avatar) and the external identities linked
  to them (`provider` + `subject`, email as the provider reported it). The first
  sign-in creates the user; deleting the account runs delete hooks first.
- `identity` — sign-in with Google (OpenID Connect, authorization code with
  PKCE, `state` and `nonce`, single-use login attempts that expire in 10 minutes)
  and sessions: a random 128-bit token in an `HttpOnly`, `SameSite=Lax` cookie,
  only its SHA-256 stored, sliding expiry (30 days, renewed at most hourly).
- `agents` — access for AI agents to the MCP server: an OAuth 2.1
  authorization server for MCP clients (metadata RFC 8414, protected resource
  metadata RFC 9728, dynamic client registration RFC 7591, authorization code
  with mandatory PKCE S256, rotating refresh tokens, revocation RFC 7009) and
  personal access tokens for agents that take a static token. Scopes are
  `decks:read` and `decks:write`; the user picks read-only or read and write
  on the consent screen and can only narrow what the client asked for.

The modules never import each other; `internal/app` adapts accounts for
identity and wires the delete hooks: an account deletion first ends the
subscription and removes billing data (`mneme.billing.v1.UserDataService/DeleteUserData`),
then the user's cards data (gRPC `mneme.cards.v1.UserDataService/DeleteUserData`),
then assistant chats, reports and pending actions
(`mneme.assistant.v1.UserDataService/DeleteUserData`),
then their files (`mneme.drive.v1.UserDataService/DeleteUserData`), then the
sessions, then agent tokens and pending codes, then the user.

## http

| route | access | what |
| --- | --- | --- |
| `GET /auth/google/login?return_to=/path` | public | redirect to Google |
| `GET /auth/google/callback` | public | finish sign-in, set the cookie, redirect to `return_to` (errors: `/?auth_error=cancelled\|expired\|rejected\|failed`) |
| `POST /auth/logout` | public | close the session, clear the cookie |
| `GET /auth/status` | public | `{"authenticated":bool,"userId","expiresAt"}`, refreshes the cookie expiry |
| `GET /auth/session` | gateway only | forward-auth check: `204` + `X-User-ID` and `X-User-Role`, `401` (also for a blocked account), or `403` for writes from a foreign `Origin` |
| `GET /auth/admin` | gateway only | the same check for `/api/admin/*`, `403` unless the role is `admin` |
| `GET/PATCH/DELETE /api/users/me` | via gateway | profile with `role`, rename (`{"displayName"}`), delete account |
| `GET /.well-known/oauth-authorization-server` | public | OAuth server metadata |
| `GET /.well-known/oauth-protected-resource[/mcp]` | public | metadata of the MCP resource (`<origin>/mcp`) |
| `POST /oauth/register` | public, rate limited | dynamic client registration; public clients only (`token_endpoint_auth_method: none`) |
| `GET /oauth/authorize` | public | validates the request and redirects to the consent page `/connect/{id}`; bad `client_id`/`redirect_uri` go to `/connect?error=…`, other errors back to the client |
| `POST /oauth/token` | public, rate limited | `authorization_code` (PKCE) and `refresh_token` grants, form encoded |
| `POST /oauth/revoke` | public, rate limited | revokes an access or refresh token |
| `GET /auth/agent` | gateway only | forward-auth for `/mcp`: `204` + `X-User-ID`, `X-Agent-Scope` (`read`\|`write`), `X-Agent-Token`; `401` with `WWW-Authenticate: Bearer resource_metadata=…` |
| `GET/POST /api/users/connect/{id}` | via gateway | consent screen data; `{"approve","scope"}` → `{"redirect"}` back to the client |
| `GET/POST /api/users/agent-tokens`, `DELETE /api/users/agent-tokens/{id}` | via gateway | list personal tokens and connected apps, create a personal token (`{"name","scope"}`, the secret is shown once), revoke |

`return_to` accepts only same-site paths, so sign-in can't be used as an open redirect.

Agent access in detail:

- secrets are random 130-bit strings with a kind prefix (`mneme_pat_`,
  `mneme_at_`, `mneme_rt_`, `mneme_ac_`); only SHA-256 hashes are stored and
  the list shows the first characters
- authorization requests live 10 minutes, codes 2 minutes and are single use,
  access tokens 1 hour, refresh tokens 30 days and rotate on every use (a
  reused refresh token is rejected); personal tokens do not expire, at most
  20 per user
- redirect URIs: `https`, `http` only for loopback (any port, RFC 8252),
  private-use schemes like `cursor://`; never `javascript:`, `data:`, `file:`
  and the like; exact match otherwise
- the consent screen is a page of the web app behind the normal session, so
  agents never see the session cookie; `iss` is added to every redirect
- clients without tokens are removed after a week; `register`, `token` and
  `revoke` allow 30 requests a minute per address

## grpc

`mneme.users.v1.UserService`: `GetUser`, `BatchGetUsers` (up to 100 ids), on
`MNEME_GRPC_ADDR` (`:9090`). Standard gRPC health service included.

`mneme.users.v1.AdminService` for the admin service: `ListAccounts` (search by name, email or
id), `GetAccount`, `ListSessions`, `ListAgentTokens`, `BlockAccount` (also revokes sessions and
agent tokens), `UnblockAccount`, `RevokeSession`, `RevokeAllSessions`, `RevokeAgentToken`,
`DeleteAccount` (the usual deletion with all hooks).

Audit: user actions are recorded in `audit_events` of this service's database (shared migrations from `mneme-kit/audit`, applied by the infra `<service>-audit-migrate` job), served by `mneme.audit.v1.AuditService/ListEvents` and erased by `DeleteUserData`.

## roles and blocking

`users.role` is `user` or `admin`. It is changed only from the command line in the container:

```
mneme-users admin grant <email|user id>
mneme-users admin revoke <email|user id>
```

(`task admin:grant -- <email>` in infra). A blocked account (`blocked_at`) is refused by
`/auth/session`, `/auth/agent` and the Google callback (`/?auth_error=rejected`).

## config

| env | default |
| --- | --- |
| `MNEME_HTTP_ADDR` / `MNEME_GRPC_ADDR` | `:8080` / `:9090` |
| `MNEME_ACCOUNTS_DATABASE_URL`, `MNEME_IDENTITY_DATABASE_URL`, `MNEME_AGENTS_DATABASE_URL` | required |
| `MNEME_IDENTITY_PUBLIC_ORIGIN` | required, e.g. `https://mneme.app`; also the redirect URI base (`/auth/google/callback`) and the only origin allowed to write |
| `MNEME_IDENTITY_GOOGLE_ISSUER` | `https://accounts.google.com` |
| `MNEME_IDENTITY_GOOGLE_CLIENT_ID`, `MNEME_IDENTITY_GOOGLE_CLIENT_SECRET` | required |
| `MNEME_IDENTITY_SESSION_TTL` / `_SESSION_RENEW_AFTER` / `_LOGIN_TTL` | `720h` / `1h` / `10m` |
| `MNEME_IDENTITY_COOKIE_NAME` / `_COOKIE_SECURE` | `mneme_session` / `true` |
| `MNEME_CARDS_GRPC_TARGET` | required, e.g. `cards:9090` |
| `MNEME_CARDS_TIMEOUT` | `10s` |
| `MNEME_DRIVE_GRPC_TARGET` | required, e.g. `drive:9090` |
| `MNEME_DRIVE_TIMEOUT` | `10s` |
| `MNEME_ASSISTANT_GRPC_TARGET` | required, e.g. `assistant:9090` |
| `MNEME_BILLING_GRPC_TARGET` | required, e.g. `billing:9090`; billing data is deleted first on account deletion |
| `MNEME_ASSISTANT_TIMEOUT` | `10s` |
| `MNEME_AUTH_USER_ID_HEADER` / `_ROLE_HEADER` | `X-User-ID` / `X-User-Role` |
| `MNEME_AUDIT_DATABASE_URL` | required; this service's own database |
| `MNEME_AUDIT_RETENTION` / `_PURGE_EVERY` | `8760h` / `24h` |
| `MNEME_AGENTS_REQUEST_TTL` / `_CODE_TTL` / `_ACCESS_TTL` / `_REFRESH_TTL` | `10m` / `2m` / `1h` / `720h` |
| `MNEME_AGENTS_MAX_PERSONAL_TOKENS` | `20` |
| `MNEME_AGENTS_RATE_LIMIT` / `_RATE_WINDOW` | `30` / `1m` |
| `MNEME_AGENTS_SCOPE_HEADER` / `_TOKEN_HEADER` | `X-Agent-Scope` / `X-Agent-Token` |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_TELEMETRY_*` | as in mneme-cards (service name `mneme-users`) |

## development

```
task test / task test:race / task lint
task generate           # sqlc + mockery
task test:integration   # against the infra postgres
task run                # needs the infra postgres, the other services and a Google client
task docker:build       # context is the parent folder until kit and contracts are published
```

Sign-in needs a real Google OAuth client locally too: pass
`MNEME_IDENTITY_GOOGLE_CLIENT_ID` and `_SECRET` to `task run`.
