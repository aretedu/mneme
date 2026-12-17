---
id: visitors
type: feature
title: Visitors in the admin console
summary: The owner sees who opens the site, guests included: IP, country, browser, pages, referrers, daily counts; a guest's views join the account after sign-in. Kept 90 days.
tags: [feature, admin, analytics, privacy]
related: [admin, admin-group, admin-context, adr-0034-first-party-visitor-tracking, browser-testing-without-google, account-deletion-flow]
sources: [internal/admin/visits/usecase/service.go, internal/admin/visits/adapter/in/rest/rest.go, internal/admin/visits/domain/visits.go, internal/admin/visits/adapter/out/postgres/queries/visits.sql, internal/users/identity/adapter/in/rest/handler.go::Handler.visitor, web/src/lib/visits.ts, web/src/components/AdminVisitors.tsx]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# Visitors in the admin console

The console lists every browser that opened the site, signed in or not, with its IP, country and
pages, so the owner knows guests are coming and from where. Status: built 2026-12-17, checked through
the real Caddyfile with a test user and curl guests ([ADR-0034](../decisions/ADR-0034-first-party-visitor-tracking.md)).

## Rules
- Admin pages are not counted (`web/src/lib/visits.ts::shouldTrack`, `visits.test.ts`).
- Paths lose the query; `/shared/<token>` and `/connect/<code>` become `/shared/*`, `/connect/*`;
  referrers keep origin plus path, same-origin ones are dropped (`domain/visits_test.go`).
- The IP comes only from `X-Client-IP`, set by the gateway; a client-sent value is overwritten.
- Visitors and views live 90 days (`MNEME_VISITS_KEEP`) and go with the account.
- Bots (user agent pattern, empty agent, `navigator.webdriver`) are kept but left out of the summary.

## Flows
1. Any page, signed in or not: the beacon posts `{path, referrer, automated}` to `/api/visits`;
   the referrer is sent only with the first view of a tab.
2. Caddy `(visitor)` → `/auth/visitor` (always 204, user headers only with a valid session) →
   `visits` handler: reads or sets the `mneme_visitor` cookie, records the view, upserts the visitor
   (`user_id` is kept once known).
3. `/admin/visitors`: totals for 7/30/90 days (visitors, guests, users, views, bots), views per day
   in the admin's time zone, top pages, referrers and countries; the list filters by kind and IP prefix
   with a keyset cursor.
4. `/admin/visitors/<id>`: facts and the view timeline; `/admin/u/<id>/visits`: the user's
   browsers and views, including those made before sign-in.

## Entry points
- REST `internal/admin/visits/adapter/in/rest/rest.go` (`PublicRoutes`, `AdminRoutes`); usecase
  `usecase/service.go`; queries `adapter/out/postgres/queries/visits.sql`.
- Web `web/src/lib/visits.ts` (`usePageViews` in `App.tsx` Screens), `components/AdminVisitors.tsx`.

## Integration
- Gateway: `request_header X-Client-IP {client_ip}`, `(visitor)`, `@visits` in `infra/gateway/Caddyfile`.
- Users group: `/auth/visitor`; names in the list come from accounts `BatchGet` (`internal/mneme/bridges.go::visitorNames`).
- Account deletion: `admin.Group.DeleteUserData` is the last step of `userData`.

## Gotchas
- Locally without Cloudflare the IP is the Docker bridge (`172.x`) and the country is empty.
- A guest view before sign-in keeps `user_id` empty in `page_views`; the link is the visitor row.
- Over the rate limit the beacon answers 204 and records nothing, so counts can be low under a burst.
- The cookie is Secure: plain `http://` on a non-localhost host never sends it back, so every view
  looks like a new visitor there.
