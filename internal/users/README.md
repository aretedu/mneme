## users group

Users of the mneme platform: who you are (`accounts`), how you signed in
(`identity`) and which AI agents may act for you (`agents`). A group of the
mneme monolith (`internal/users`); the app is built and run from the repo root
([README](../../README.md)), shared Go code is in [kit](../../kit).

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

The modules never import each other; `users.go` and `bridge.go` adapt accounts
for identity and wire the delete hooks. An account deletion first calls the
`UserData` hook that `internal/mneme` passes in (billing ends the subscription
and removes its data, then cards, then assistant chats, reports and pending
actions, then drive files), then the sessions, then agent tokens and pending
codes, then this group's audit events, then the user.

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

## in-process API

`users.Group` gives other groups, through adapters in `internal/mneme`:
`Accounts()` (`Get`, `BatchGet` up to 100 ids, search, block, delete with all
hooks), `Sessions()` and `Agents()` (list and revoke) for the admin console,
`Audit()` for its events, and `GrantRole` for the CLI.

Audit: user actions are recorded in `users.audit_events` (shared migrations from
`kit/audit`, applied by `infra/postgres/migrate.sh`) and erased with the account.

## roles and blocking

`users.role` is `user` or `admin`. It is changed only from the command line in the container:

```
mneme admin grant <email|user id>
mneme admin revoke <email|user id>
```

(`task infra:admin:grant -- <email>` from the repo root). A blocked account (`blocked_at`) is refused by
`/auth/session`, `/auth/agent` and the Google callback (`/?auth_error=rejected`).

## config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers,
audit) are in the root [README](../../README.md). The group reads:

| env | default |
| --- | --- |
| `MNEME_ACCOUNTS_MAX_BODY_BYTES` | `65536` |
| `MNEME_IDENTITY_PUBLIC_ORIGIN` | required, e.g. `https://mneme.app`; also the redirect URI base (`/auth/google/callback`) and the only origin allowed to write |
| `MNEME_IDENTITY_GOOGLE_ISSUER` | `https://accounts.google.com` |
| `MNEME_IDENTITY_GOOGLE_CLIENT_ID`, `MNEME_IDENTITY_GOOGLE_CLIENT_SECRET` | required |
| `MNEME_IDENTITY_SESSION_TTL` / `_SESSION_RENEW_AFTER` / `_LOGIN_TTL` | `720h` / `1h` / `10m` |
| `MNEME_IDENTITY_COOKIE_NAME` / `_COOKIE_SECURE` | `mneme_session` / `true` |
| `MNEME_AGENTS_REQUEST_TTL` / `_CODE_TTL` / `_ACCESS_TTL` / `_REFRESH_TTL` | `10m` / `2m` / `1h` / `720h` |
| `MNEME_AGENTS_TOUCH_EVERY` / `_STALE_CLIENTS_TTL` | `1m` / `168h` |
| `MNEME_AGENTS_MAX_PERSONAL_TOKENS` | `20` |
| `MNEME_AGENTS_RATE_LIMIT` / `_RATE_WINDOW` | `30` / `1m` |
| `MNEME_AGENTS_SCOPE_HEADER` / `_TOKEN_HEADER` | `X-Agent-Scope` / `X-Agent-Token` |

Sign-in needs a real Google OAuth client locally too: put
`MNEME_GOOGLE_CLIENT_ID` and `_SECRET` in `infra/.env`.
