---
id: public-origin-must-match
type: gotcha
title: Public origin must match the browser address
summary: MNEME_PUBLIC_ORIGIN is the OAuth redirect base, the only origin allowed to write, the OAuth issuer and the MCP URL in SKILL.md; a mismatch breaks sign-in, writes or agents.
tags: [gotcha, auth, config]
related: [users-group, assistant-group, web-app]
sources: [infra/compose.yaml, internal/users/README.md, docs/features/auth/known-gotchas.md, docs/features/ai-agents/known-gotchas.md]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
---
**Symptom:** sign-in returns to the wrong host, writes get 403, or MCP clients fail discovery.

**Cause:** `MNEME_PUBLIC_ORIGIN` (infra `.env`) feeds `MNEME_IDENTITY_PUBLIC_ORIGIN` in users and `MNEME_PUBLIC_ORIGIN` in assistant.

**Fix:** set it to the exact address in the browser (`http://localhost`, or `http://localhost:5173` with Vite).

**Detect earlier:** `GET /.well-known/oauth-authorization-server` shows the issuer; compare with the address bar.
