---
id: adr-0034-first-party-visitor-tracking
type: adr
title: First-party page views with IP in the admin group
summary: The web app sends a beacon per route; the gateway adds the client IP, a first-party cookie links a guest to the later account; kept 90 days, deleted with the account, no third-party analytics.
tags: [decision, admin, privacy, analytics, gateway]
related: [visitors, admin-group, admin-context, invariants, adr-0002-gateway-forward-auth, adr-0027-admin-console-and-role, account-deletion-flow]
sources: [internal/admin/visits/module.go, internal/admin/visits/adapter/in/rest/rest.go, internal/admin/visits/domain/visits.go, internal/users/identity/adapter/in/rest/handler.go::Handler.visitor, infra/gateway/Caddyfile, web/src/lib/visits.ts]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
decision: accepted
---
# ADR-0034: First-party page views with IP in the admin group

Date: 2026-12-17 · Decision: accepted · Deciders: owner

## Context
The console showed only registered users. The owner wants to know that guests open the site, from
where, and with which IP. Production sits behind Cloudflare, which keeps the client IP in
`CF-Connecting-IP` and the country in `CF-IPCountry`; Caddy already trusts private ranges and
reads `CF-Connecting-IP` as `{client_ip}`.

## Decision
- Page views, not raw HTTP logs: the SPA posts `{path, referrer, automated}` to `POST /api/visits`
  on each new path (`web/src/lib/visits.ts`), skipping `/admin`.
- The gateway overwrites `X-Client-IP` with `{client_ip}`; the app takes the IP only from that
  header and the country from `CF-IPCountry`.
- A random visitor id (uuid v4) lives in the first-party cookie `mneme_visitor` (HttpOnly, Secure,
  SameSite=Lax, one year). Caddy's `(visitor)` snippet asks `/auth/visitor`, which always answers
  204 and adds `X-User-ID` only for a valid session, so a guest's earlier views join the account.
- Stored in schema `admin` (module `visits`): `visitors` and `page_views`, purged after 90 days
  (`MNEME_VISITS_KEEP`), deleted with the account. Query strings dropped, share and connect tokens
  masked, referrers cut to origin plus path. Bots flagged by user agent or `navigator.webdriver`.
- Per-IP rate limit in memory (60 a minute); over the limit the beacon still answers 204.

## Consequences
- Admin pages `/admin/visitors`, `/admin/visitors/<id>` and the user tab «Візити».
- The IP is personal data: retention and deletion must hold, see [invariants](../architecture/invariants.md).
- Blockers and disabled JavaScript hide views; crawlers that run no JS are not seen at all.
- The rate limit is per process: two app replicas double it.

## Alternatives considered
- Cloudflare Web Analytics: no IPs, no link to accounts.
- Caddy access logs in VictoriaLogs: every asset request, no SPA routes, no link to accounts.
- A third-party tracker: sends visitor data out and needs a consent banner.

## Revisit when
The site serves EU visitors at scale (a consent notice may be needed for the cookie), or the app runs
more than one replica (move the limiter to Postgres or the gateway).
