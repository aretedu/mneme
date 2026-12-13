---
id: test-proxy-hides-gateway-routes
type: gotcha
title: Test proxies hide gateway bugs
summary: A hand-written test proxy once made a missing /api/plugins route and a CSP blob: block invisible; always test through the real Caddyfile.
tags: [gotcha, testing, gateway]
related: [browser-testing-without-google, infra-stack]
sources: [infra/gateway/Caddyfile, 13b95bd]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
**Symptom:** a feature works in local tests but 404s or is blocked by CSP behind the gateway.

**Cause:** on 2026-11-16 the test proxy routed every `/api/*` and set no CSP; the real gateway lacked `/api/plugins`
(fixed in 13b95bd) and CSP `media-src` blocked `blob:` previews.

**Fix:** add a new route prefix to the right matcher in `infra/gateway/Caddyfile` and to `internal/mneme/mneme.go::Routes.prefixes`, and adjust CSP, in the same batch as the feature.

**Detect earlier:** use [browser-testing-without-google](../patterns/browser-testing-without-google.md) and watch the console for CSP errors.
