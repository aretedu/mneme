---
id: auth
type: feature
title: Auth (sign-in, sessions, account deletion)
summary: People sign in with Google only; a server-side session cookie is checked by the gateway on every API call; deleting the account erases the user's data in every group.
tags: [feature, auth, users, sessions]
related: [users-context, users-group, account-deletion-flow, adr-0006-google-only-sign-in, adr-0002-gateway-forward-auth, public-origin-must-match, browser-testing-without-google, ai-agents]
sources: [internal/users/identity/module.go, internal/users/identity/adapter/in/rest/handler.go::Routes, internal/users/identity/usecase/service.go, internal/users/identity/adapter/out/oidc/provider.go, internal/users/identity/domain/session.go::SafeReturnTo, internal/users/accounts/usecase/service.go, internal/users/users.go::New, infra/gateway/Caddyfile, web/src/components/SignIn.tsx, web/src/App.tsx, web/src/components/AccountMenu.tsx]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Auth (sign-in, sessions, account deletion)

People sign in with their Google account; users keeps the account and a server-side session, the
gateway checks the session on every `/api` call and passes the user id on. Agent tokens and the
OAuth server are in [ai-agents](ai-agents.md). Status: shipped; Google is the only provider in
production; the local stack signs in through a mock OIDC provider under the same provider name
([browser-testing-without-google](../patterns/browser-testing-without-google.md)).

## Rules

- The first sign-in creates the account; there are no passwords ([ADR-0006](../decisions/ADR-0006-google-only-sign-in.md)).
- Identity (`identity`) and the application user (`accounts`) are separate modules, so another
  provider can be added without touching user data.
- Sessions last 30 days and slide: an active session is renewed at most once an hour. Only the
  SHA-256 of the token is stored.
- Cookie `mneme_session`: `HttpOnly`, `SameSite=Lax`, `Secure` in production. Non-safe methods from
  a foreign `Origin` get 403 in the session check; that is the CSRF protection.
- `return_to` accepts only same-site paths (`session.go::SafeReturnTo`), so sign-in is no open redirect.
- Deleting the account is final: billing, cards, assistant, files, sessions and agent tokens go
  before the user row ([account-deletion-flow](../architecture/account-deletion-flow.md)).

## Flows

Sign in:
1. The web app calls `GET /auth/status`; signed out, `SignIn` links to `/auth/google/login?return_to=<path>`.
2. identity stores a login attempt (state, nonce, PKCE verifier, return_to; 10 minutes, single use)
   in `login_attempts` and redirects to Google.
3. `/auth/google/callback`: identity takes the attempt, exchanges the code, verifies the ID token
   and nonce, calls `accounts.SignIn` (find the `(provider, subject)` identity or create a user).
4. A random token goes to the cookie, its hash to `sessions`; the browser returns to `return_to`.
   Errors go to `/?auth_error=cancelled|expired|rejected|failed`.

Every API call:
1. Caddy strips client-sent `X-User-ID` and asks `GET /auth/session` (`forward_auth`) with the method.
2. identity finds the session hash, refuses foreign-origin writes, renews if older than an hour,
   answers 204 with `X-User-ID`.
3. Caddy forwards `X-User-ID`; the app trusts it through `kit/auth.TrustedHeader`.

Delete the account: `DELETE /api/users/me` runs the delete hooks, then the web app signs out.

## Entry points

- `internal/users/identity/adapter/in/rest/handler.go::Routes`: login, callback, logout, status, session check.
- `internal/users/identity/usecase/service.go`: login attempts, sessions, sliding renewal;
  `adapter/out/oidc/provider.go`: the Google client.
- `internal/users/accounts/usecase/service.go`: sign-in upsert, profile, deletion with hooks;
  hook order in `internal/users/users.go::New`.
- `infra/gateway/Caddyfile` snippet `signed_in`, used by every `/api` route.
- Web: `SignIn.tsx`, session bootstrap in `App.tsx`, `AccountMenu.tsx` (sign out, delete account, AI agents).

## Integration

| with | how | breaks if changed |
|---|---|---|
| gateway | `forward_auth` → `/auth/session`, header `X-User-ID` | every `/api` route |
| registry | `internal/mneme/bridges.go::authors` reads display names | author labels |
| billing, cards, assistant, drive | `DeleteUserData` through `bridges.go::userData` | deletion leaves data behind |
| ai-agents | same schema, `/auth/agent` for MCP | agent access |

## Gotchas

- `MNEME_IDENTITY_PUBLIC_ORIGIN` must equal the browser address ([public-origin-must-match](../gotchas/public-origin-must-match.md)); locally it is fixed to `http://localhost`, and Vite on :5173 reuses that session through its proxy.
- Identities are keyed by provider name and subject, so typing a Google subject on the local page opens that account.
- `/auth/status` is not behind `forward_auth`: it reads the cookie itself and clears a dead one.
- Test proxies that inject `X-User-ID` must also stub `/auth/status`; prefer the local provider
  ([browser-testing-without-google](../patterns/browser-testing-without-google.md)).
