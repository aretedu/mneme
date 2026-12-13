---
id: adr-0006-google-only-sign-in
type: adr
title: Google-only sign-in, cookie sessions
summary: No own passwords: Google OIDC (PKCE, state, nonce) creates the account; sessions are random tokens in an HttpOnly cookie, only SHA-256 stored; identity and accounts are separate modules.
tags: [decision, auth, users]
related: [users-group, adr-0002-gateway-forward-auth]
sources: [internal/users/README.md, internal/users/identity, internal/users/accounts]
status: active
confidence: verified
last_verified: 2026-11-30@b19f610
decision: accepted
---
# ADR-0006: Google-only sign-in, cookie sessions

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
The owner wanted no password handling; another provider may come later.

## Decision
Module `identity` does OIDC sign-in and sessions (30 days sliding, renewed at most hourly,
`SameSite=Lax`); module `accounts` owns users and linked identities (`provider` + `subject`).
Locally a mock OIDC server stands in for Google; a real Google client works locally since 2026-11-11.

## Consequences
- Adding a provider means a new identity adapter, not a schema change.
- Production needs its own redirect URI and a published consent screen.

## Revisit when
Users without Google accounts must sign in.
