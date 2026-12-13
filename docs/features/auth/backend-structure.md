# Backend structure

users has three modules wired in `internal/mneme/`; they never import each
other.

## identity

- `usecase.Service`: `Begin(returnTo)`, `Complete(state, code)`,
  `Authenticate(token)`, `Logout(token)`, `Forget(userID)`
- ports: `Provider` (OIDC), `Accounts` (sign-in upsert, implemented by the
  app bridge over accounts), `Repository` (Postgres)
- HTTP: `GET /auth/google/login`, `GET /auth/google/callback`,
  `POST /auth/logout`, `GET /auth/status`, `GET /auth/session` (gateway only)
- config `MNEME_IDENTITY_*`: public origin, Google issuer and client,
  session TTL 720h, renew after 1h, login TTL 10m, cookie name and `Secure`

## accounts

- `SignIn(profile)`, `Get`, `Rename`, `Delete` with `OnDelete` hooks
- HTTP (behind the gateway): `GET/PATCH/DELETE /api/users/me`
- `Accounts().BatchGet` for registry author names and the admin console (≤ 100)

## Bootstrap

`internal/users/users.go::New` builds the `accounts`, `identity` and `agents`
modules on one pool (schema `users`, separate migration tables) and registers
delete hooks in this order: the `UserData` hook (billing, cards, assistant,
drive through `internal/mneme/bridges.go::userData`), identity, agents, users
audit events. `internal/mneme` runs it inside the one app.
