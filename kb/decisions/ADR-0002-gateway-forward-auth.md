---
id: adr-0002-gateway-forward-auth
type: adr
title: Gateway forward_auth, services trust X-User-ID
summary: Caddy authenticates every /api and /mcp request with users (forward_auth) and passes X-User-ID; services trust that header and never see cookies or tokens.
tags: [decision, security, gateway, auth]
related: [system-overview, invariants, users-group, infra-stack]
sources: [infra/gateway/Caddyfile, kit/auth, internal/users/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
decision: accepted
---
# ADR-0002: Gateway forward_auth, services trust X-User-ID

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
Several services need the caller's identity; sign-in lives only in users.

## Decision
Caddy (chosen by the owner over nginx) is the single entry. Protected routes call
`users:8080/auth/session` (cookie) or `/auth/agent` (bearer token for `/mcp`) via `forward_auth`
and copy `X-User-ID` (plus `X-Agent-Scope`, `X-Agent-Token`) into the upstream request. Client-sent
copies of these headers are stripped first. Services read the id with `kit/auth` middleware.

## Consequences
- Services must not be reachable except through the gateway (no published ports).
- Origin checking for writes happens once, in `/auth/session`.
- gRPC between services has no caller auth yet (mTLS or tokens is a production prerequisite).
- Local tests can bypass Google by replacing the `(signed_in)` snippet with a fixed header,
  see [browser-testing-without-google](../patterns/browser-testing-without-google.md).

## Alternatives considered
JWT validated in every service: more moving parts and key distribution for no gain on one origin.

## Revisit when
Services are exposed outside one network, or gRPC calls cross trust boundaries.
