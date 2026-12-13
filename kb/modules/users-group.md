---
id: users-group
type: module
title: users group
summary: Accounts, Google sign-in with cookie sessions, forward-auth endpoints for the gateway, OAuth 2.1 server and personal tokens for AI agents, and account deletion across groups.
tags: [module, users, auth, oauth]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, adr-0006-google-only-sign-in, adr-0002-gateway-forward-auth, adr-0012-mcp-agents-and-ai-lock, account-deletion-flow]
sources: [internal/users/README.md, internal/users/users.go, internal/users/accounts, internal/users/identity, internal/users/agents]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# users group

Responsibility: who the user is, how they signed in, which agents may act for them.
Modules: `accounts`, `identity`, `agents` (never import each other; `internal/users/bridge.go`
adapts accounts for identity). Routes, config and token lifetimes: `internal/users/README.md`.

## Depends on / used by
- Gateway calls `/auth/session` (cookie) and `/auth/agent` (bearer) on every protected request.
- Calls the `UserData` hook (`internal/mneme/bridges.go::userData`: billing, cards, assistant, drive) on account deletion ([account-deletion-flow](../architecture/account-deletion-flow.md)).
- `Accounts().BatchGet` gives registry author names (`internal/mneme/bridges.go::authors`).
- `Accounts()`, `Sessions()`, `Agents()` back the admin console (`internal/mneme/adminusers.go`).

## Invariants
- Only SHA-256 of session tokens and agent secrets is stored; secrets carry kind prefixes
  (`mneme_pat_`, `mneme_at_`, `mneme_rt_`, `mneme_ac_`) and are shown once.
- `return_to` accepts same-site paths only (no open redirect).
- `/auth/session` refuses writes whose `Origin` differs from `MNEME_IDENTITY_PUBLIC_ORIGIN` (403).
- Refresh tokens rotate; a reused refresh token is rejected. Codes are single use, 2 minutes.
- Consent can only narrow the requested scope; redirect URIs: https, loopback http, private schemes, never `javascript:`/`data:`/`file:`.
- `/auth/status` is public and reads the cookie itself (not behind forward_auth).
- `users.role` is `user` or `admin`, changed only by `mneme admin grant|revoke <email|id>`;
  `/auth/session` returns it as `X-User-Role`, `/auth/admin` is 403 for non-admins
  (`identity/adapter/in/rest/handler_test.go::TestAdminForwardAuth`).
- A blocked account is refused by `/auth/session`, `/auth/agent` and the Google callback; blocking
  revokes sessions and agent tokens in the same call.

## Decisions (cheap to reverse)
- Rate limits (`register`, `token`, `revoke`: 30/min per address) and stale-client cleanup live in
  memory per instance (`internal/agents/memstore`); cleanup runs on the next registration, not on a timer.

## Status
Done: sign-in, sessions, profile, deletion, OAuth + PAT (2026-11-17). Open: second provider, prod
redirect URI and consent screen.
