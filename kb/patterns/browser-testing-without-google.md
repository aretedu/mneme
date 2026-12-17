---
id: browser-testing-without-google
type: pattern
title: Browser testing without real Google
summary: The local stack signs in through a mock OIDC provider at oidc.localhost:8090 with a one-click page; any name is a stable account, task infra:accounts lists subjects, task smoke drives it with curl.
tags: [pattern, testing, web, gateway, auth]
related: [adr-0036-ci-cd-and-local-sign-in, adr-0002-gateway-forward-auth, test-proxy-hides-gateway-routes, web-app, infra-stack]
sources: [infra/compose.yaml, infra/oidc/login.html, test/smoke/smoke.sh, infra/Taskfile.yaml, internal/users/identity/adapter/out/oidc/provider.go]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
---
# Browser testing without real Google

## When
Any local check that needs a signed-in person: the UI in a browser, curl against `/api/*`, several
people at once (sharing, registry copies), admin pages.

## How
1. `task infra:up`, open http://localhost, press «Увійти через Google». It goes to the mock provider
   (`oidc` service, navikt mock-oauth2-server) whose page `infra/oidc/login.html` offers «Власник»,
   «Олена», «Тарас» or any latin name. The name becomes the subject `local-<name>` and the email
   `<name>@mneme.local`, so the same name always opens the same account.
2. To enter an account made earlier (also one from real Google), take its subject from
   `task infra:accounts` and type it under «Увійти в наявний акаунт за subject».
3. Admin pages: `task infra:admin:grant -- owner@mneme.local` once.
4. Two browsers or a private window give two people at once.
5. Scripts: `test/smoke/smoke.sh` (`task smoke`) shows the sign-in with curl: follow
   `/auth/google/login`, POST `username` and `claims` to the provider, follow the callback with a
   cookie jar; curl needs `--resolve oidc.localhost:8090:127.0.0.1`.
6. Vite (`task web`) shares the session: sign in on http://localhost once, the cookie is not
   bound to the port and the dev proxy rewrites `Origin`.

## Why
The real flow stays in use (state, PKCE, nonce, cookie, `forward_auth`, the foreign-origin refusal),
so nothing in the app or the Caddyfile differs from production. It works because `*.localhost`
resolves to 127.0.0.1 in browsers and curl, and inside Docker the provider has the network alias
`oidc.localhost` and the same port, so the issuer URL is identical for the browser and the app.
The earlier temporary gateway with a fixed `X-User-ID` skipped sessions and allowed one user only.

## Check
`task smoke` ends with `smoke passed`; CI job `smoke` runs the same script on every pull request.
