# Backend structure

users has three modules wired in `users/internal/app`; they never import each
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
- gRPC `mneme.users.v1.UserService`: `GetUser`, `BatchGetUsers` (≤ 100)

## Bootstrap

`kit/service` loads config, starts HTTP and gRPC, opens the `accounts`,
`identity` and `agents` pools (one `users` database, separate migration
tables) and registers delete hooks in this order: billing, cards, assistant,
drive, identity, agents.
