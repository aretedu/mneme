## mneme-users

Users of the mneme platform: who you are (`accounts`) and how you signed in
(`identity`). Shared Go code comes from [mneme-kit](../kit), gRPC contracts
from [mneme-contracts](../contracts); the stack runs from [mneme-infra](../infra).

## modules

- `accounts` — users (display name, avatar) and the external identities linked
  to them (`provider` + `subject`, email as the provider reported it). The first
  sign-in creates the user; deleting the account runs delete hooks first.
- `identity` — sign-in with Google (OpenID Connect, authorization code with
  PKCE, `state` and `nonce`, single-use login attempts that expire in 10 minutes)
  and sessions: a random 128-bit token in an `HttpOnly`, `SameSite=Lax` cookie,
  only its SHA-256 stored, sliding expiry (30 days, renewed at most hourly).

The modules never import each other; `internal/app` adapts accounts for
identity and wires the delete hooks: an account deletion first removes the
user's cards data (gRPC `mneme.cards.v1.UserDataService/DeleteUserData`),
then audio characters, clips and jobs (`mneme.audio.v1.UserDataService/DeleteUserData`),
then their files (`mneme.drive.v1.UserDataService/DeleteUserData`), then the
sessions, then the user.

## http

| route | access | what |
| --- | --- | --- |
| `GET /auth/google/login?return_to=/path` | public | redirect to Google |
| `GET /auth/google/callback` | public | finish sign-in, set the cookie, redirect to `return_to` (errors: `/?auth_error=cancelled\|expired\|rejected\|failed`) |
| `POST /auth/logout` | public | close the session, clear the cookie |
| `GET /auth/status` | public | `{"authenticated":bool,"userId","expiresAt"}`, refreshes the cookie expiry |
| `GET /auth/session` | gateway only | forward-auth check: `204` + `X-User-ID`, `401`, or `403` for writes from a foreign `Origin` |
| `GET/PATCH/DELETE /api/users/me` | via gateway | profile, rename (`{"displayName"}`), delete account |

`return_to` accepts only same-site paths, so sign-in can't be used as an open redirect.

## grpc

`mneme.users.v1.UserService`: `GetUser`, `BatchGetUsers` (up to 100 ids), on
`MNEME_GRPC_ADDR` (`:9090`). Standard gRPC health service included.

## config

| env | default |
| --- | --- |
| `MNEME_HTTP_ADDR` / `MNEME_GRPC_ADDR` | `:8080` / `:9090` |
| `MNEME_ACCOUNTS_DATABASE_URL`, `MNEME_IDENTITY_DATABASE_URL` | required |
| `MNEME_IDENTITY_PUBLIC_ORIGIN` | required, e.g. `https://mneme.app`; also the redirect URI base (`/auth/google/callback`) and the only origin allowed to write |
| `MNEME_IDENTITY_GOOGLE_ISSUER` | `https://accounts.google.com` |
| `MNEME_IDENTITY_GOOGLE_CLIENT_ID`, `MNEME_IDENTITY_GOOGLE_CLIENT_SECRET` | required |
| `MNEME_IDENTITY_SESSION_TTL` / `_SESSION_RENEW_AFTER` / `_LOGIN_TTL` | `720h` / `1h` / `10m` |
| `MNEME_IDENTITY_COOKIE_NAME` / `_COOKIE_SECURE` | `mneme_session` / `true` |
| `MNEME_CARDS_GRPC_TARGET` | required, e.g. `cards:9090` |
| `MNEME_CARDS_TIMEOUT` | `10s` |
| `MNEME_DRIVE_GRPC_TARGET` | required, e.g. `drive:9090` |
| `MNEME_DRIVE_TIMEOUT` | `10s` |
| `MNEME_AUDIO_GRPC_TARGET` | required, e.g. `audio:9090` |
| `MNEME_AUDIO_TIMEOUT` | `10s` |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_TELEMETRY_*` | as in mneme-cards (service name `mneme-users`) |

## development

```
task test / task test:race / task lint
task generate           # sqlc + mockery
task test:integration   # against the infra postgres
task run                # needs the infra stack (postgres, mock OIDC, cards gRPC)
task docker:build       # context is the parent folder until kit and contracts are published
```

Locally the stack runs a mock OIDC provider instead of Google (see mneme-infra),
so sign-in works without a Google client.
