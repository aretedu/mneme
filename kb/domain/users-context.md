---
id: users-context
type: architecture
title: Users bounded context
summary: DDD canvas of users (generic identity plus agent access): aggregates Account with identities, Session, agent Token and OAuth Client; block and role policies; raises account deleted.
tags: [architecture, ddd, users, identity, aggregates]
related: [context-map, glossary, users-group, account-deletion-flow, adr-0006-google-only-sign-in, adr-0012-mcp-agents-and-ai-lock, adr-0027-admin-console-and-role]
sources: [internal/users/accounts/domain/user.go, internal/users/accounts/usecase/ports.go, internal/users/identity/domain/session.go, internal/users/agents/domain/domain.go, internal/users/users.go]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Users bounded context

Purpose: know who is acting, a person or an agent on their behalf. Subdomain: identity (generic,
Google does the hard part) plus agent access (needed by the core AI deck work). Code
`internal/users`, schema `users`. Module wiring: [users-group](../modules/users-group.md).
Features: [auth](../features/auth.md), [ai-agents](../features/ai-agents.md).

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Account | `accounts.User` with `accounts.Identity` | display name ≤100 runes, avatar URL ≤2048; role `user` or `admin`; one provider and subject belongs to one account (`FindByIdentity`); the email lives only in the identity | — |
| Session | `identity.Session` | only the SHA-256 of the token is stored; lasts 30 days and slides, renewed at most once an hour | account |
| Login attempt | `identity.LoginAttempt` | PKCE verifier, state, nonce and a same-site `return_to` of one Google sign-in; 10 minutes, single use | — |
| Agent token | `agents.Token` | kind `personal` (no expiry) or `oauth` (access 1 h, refresh 30 days, rotates); scope `read` or `write`; only hashes are stored | account, OAuth client |
| Authorization code | `agents.Code` | PKCE S256; single use; 2 minutes; the consent may narrow the scope, never widen it | client, account |
| OAuth client | `agents.Client` | at most 10 redirect URIs | — |

## Policies

- No own passwords: the first Google sign-in creates the account ([ADR-0006](../decisions/ADR-0006-google-only-sign-in.md)).
- A blocked account is refused at the Google callback, `/auth/session` and `/auth/agent`.
- The admin role is set only by `mneme admin grant` ([ADR-0027](../decisions/ADR-0027-admin-console-and-role.md)).
- Writes from a foreign `Origin` are refused by `/auth/session`.

## Events

| event | direction | mechanism |
|---|---|---|
| account deleted | raised | `accounts.OnDelete` hooks: other groups, then sessions, then agent tokens ([account-deletion-flow](../architecture/account-deletion-flow.md)) |

## Communication

- In: browser `/auth/*`, gateway `forward_auth` (`/auth/session`, `/auth/admin`, `/auth/agent`),
  agents `/oauth/*` and `/.well-known/*`, the CLI, the admin port.
- Out: Google OIDC; the published language of `X-User-ID` and `X-User-Role`; author names to cards.
