---
id: browser-testing-without-google
type: pattern
title: Browser testing without real Google
summary: Run a temporary Caddy with the real Caddyfile where (signed_in) is replaced by a fixed X-User-ID and /auth/status is stubbed; clean up with DELETE /api/users/me.
tags: [pattern, testing, web, gateway]
related: [adr-0002-gateway-forward-auth, test-proxy-hides-gateway-routes, web-app]
sources: [infra/gateway/Caddyfile, kb/features/auth.md]
status: active
confidence: inferred
last_verified: 2026-12-17@e6eea7e
---
# Browser testing without real Google

## When
The owner's `infra/.env` points at real Google, so the mock sign-in is not available, and a UI change must be checked in a browser.

## How
1. Build the web (`task build` in web) and copy `infra/gateway/Caddyfile` to a scratch folder.
2. Replace the `(signed_in)` snippet with `request_header X-User-ID <test uuid>` (for admin pages also
   `request_header X-User-Role admin`, and the same body for `(admin_only)`). For `(visitor)` use
   `@member not header X-Dev-Guest *` and `request_header @member X-User-ID <test uuid>`, so curl with
   `X-Dev-Guest: 1` plays a guest; `CF-Connecting-IP` from curl is trusted there and sets the IP. Stub `/auth/status` to answer
   `{"authenticated":true,"userId":"<test uuid>"}`.
3. Run Caddy on `:8088` in network `mneme_default` with `web/dist` mounted.
4. Insert the test user row into `users.users` (`task infra:psql:mneme`).
5. Afterwards call `DELETE /api/users/me` through the temp gateway (removes all the user's data) and remove the container.

## Why
A hand-written test proxy once hid a missing gateway route (`/api/plugins`) and a CSP problem (`blob:` media);
using the real Caddyfile keeps routes and CSP honest.

## Check
The page loads without the sign-in screen and the network tab shows no 401/404 on `/api/*`.
