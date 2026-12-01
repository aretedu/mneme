## mneme-infra

Local stack of the mneme platform. Expects the other repos as siblings:

```
mneme/
  infra/       this repo
  kit/         shared Go code
  contracts/   gRPC contracts
  cards/       cards service
  users/       users service (accounts, sign-in, sessions, agent access)
  drive/       drive service (files, quotas, the only S3 client)
  audio/       audio service (speech synthesis, characters, audio lessons)
  poetry/      poetry service (poems, stress marks, learning, drawings, recordings)
  assistant/   MCP server for AI agents, SKILL.md, Gemini editor assistant
  billing/     billing service (plans, subscriptions, test payments, entitlements)
  web/         UI
  go.work      local workspace, outside every repo
```

```
task up         # build and start everything
task down
task logs -- users gateway
task psql:cards / task psql:users / task psql:drive / task psql:audio / task psql:poetry / task psql:billing
task down:volumes
task seed       # demo decks and characters in the registry, author "mneme"
```

Then open http://localhost: the gateway serves the built UI and the API on one origin.

| service | address | notes |
| --- | --- | --- |
| gateway (Caddy) | http://localhost | the UI (built from `../web` into the gateway image) and the only entry to the services |
| mock OIDC | http://oidc.localhost:8090 | stands in for Google: any user name, claims as JSON |
| postgres | localhost:5432 | one database and role per service (`cards`, `users`, `drive`, `audio`, `poetry`, `assistant`, `billing`, password = name), superuser `postgres`; `postgres-provision` creates missing ones on every start, so a new service works on an old volume |
| VictoriaMetrics | http://localhost:8428/vmui | OTLP metrics from services, scrapes the gateway and the Victoria backends |
| VictoriaLogs | http://localhost:9428/select/vmui | OTLP logs |
| VictoriaTraces | http://localhost:10428 | OTLP traces from services and the gateway, read through Grafana |
| RustFS | console http://localhost:9001 | S3 storage, used only by drive (bucket `mneme-drive`, `rustfs:9000` inside the network), keys from `MNEME_STORAGE_*` in `.env` |
| Grafana | http://localhost:3000 | anonymous admin, dashboards `mneme-cards` and `mneme-users` |

## gateway

- `/auth/google/{login,callback}`, `/auth/logout`, `/auth/status` → users, public
- `/api/users/*` → users, `/api/{cards,decks,review,registry}*` → cards,
  `/api/drive/*` → drive, `/api/audio/*` → audio, `/api/poetry/*` → poetry,
  `/api/billing/*` → billing, all behind
  `forward_auth` to users' `/auth/session`: the session cookie is checked,
  writes from a foreign `Origin` are refused, and the user id is passed on as
  `X-User-ID`; a client-sent `X-User-ID` is always stripped first
- `/.well-known/oauth-*`, `/oauth/{register,authorize,token,revoke}` → users,
  public (the OAuth server for MCP clients)
- `/mcp` → assistant behind `forward_auth` to users' `/auth/agent`: the bearer
  token (OAuth or personal) is checked and the user and scope are passed on as
  `X-User-ID` and `X-Agent-Scope`; a failed check returns the `401` with
  `WWW-Authenticate` so MCP clients start the OAuth flow; client-sent
  `X-Agent-*` headers are stripped first
- `/api/billing/webhooks/*` → billing, public: payment providers sign the body, billing verifies it
- `/skill/*` → assistant, public; `/api/assistant/*` → assistant behind the session
- `/auth/session` and `/auth/agent` themselves are not routed, services publish no ports
- everything else is the UI: `/assets/*` (hashed names) with a one-year
  immutable cache and a real 404 when missing, every other path falls back to
  `index.html` with `no-cache` and a strict CSP (`'self'` only, avatars from https)
- every request gets a gateway span, so one trace covers the session check and
  the service call; Caddy exports it over OTLP/HTTP (`OTEL_*` env)

## sign-in locally

Users is configured with the mock provider as its "Google" issuer
(`http://oidc.localhost:8090/google`). Browsers resolve `*.localhost` to the
loopback, and inside the compose network `oidc.localhost` points at the mock's
fixed address, so the browser and the users container see the same issuer URL.
The sign-in page of the mock accepts any user name; put `sub`, `email`, `name`,
`picture` into the claims field to choose who you are.

Settings come from `.env` (ignored by git, see `.env.example`):

| variable | default |
| --- | --- |
| `MNEME_PUBLIC_ORIGIN` | `http://localhost` |
| `MNEME_GOOGLE_ISSUER` | the mock provider |
| `MNEME_GOOGLE_CLIENT_ID`, `MNEME_GOOGLE_CLIENT_SECRET` | the mock's dummy client |
| `MNEME_GEMINI_API_KEY` | empty: the editor assistant is off; a key from Google AI Studio turns it on |
| `MNEME_JEV_API_KEY` | empty: the assistant chat is off; a TypeSafe AI key turns on message classification |
| `MNEME_ANTHROPIC_API_KEY` | empty: the chat still triages and escalates but cannot act on decks; an Anthropic key lets it create and edit decks and cards |
| `MNEME_CONCIERGE_DEVELOPER_IDS` | comma-separated user ids that see the «Звернення» inbox |
| `MNEME_CONCIERGE_WEBHOOK_URL` | optional; posts a link to each new report, never the user's text |
| `MNEME_BILLING_FAKE_SECRET` | `mneme-local-fake-payments`: HMAC key of the fake payment provider's webhooks |
| `MNEME_BILLING_MONTH_LENGTH` | `0s` (calendar month); e.g. `5m` makes billing periods short to test renewals |

Real Google: in Google Cloud Console configure the OAuth consent screen, create
an OAuth client of type "Web application" with the redirect URI
`<MNEME_PUBLIC_ORIGIN>/auth/google/callback`, then put
`MNEME_GOOGLE_ISSUER=https://accounts.google.com` and the client id and secret
into `.env` and `task up`.

Working on the UI with hot reload: `task dev` in `../web` proxies to the gateway;
set `MNEME_PUBLIC_ORIGIN=http://localhost:5173` so sign-in returns to Vite.

## CI

Reusable workflows for every repo live in `.github/workflows`; a repo calls
one with its own values, pinned to the moving tag `ci-v1`:

| workflow | for | jobs |
| --- | --- | --- |
| `go.yml` | cards, users, kit | `lint` (`task lint`, `go mod tidy -diff`), `test` (`task test:race`), `integration` (`task test:integration` against a postgres service, only with `postgres-database`), `image` (only with `image`) |
| `proto.yml` | contracts | `buf` (lint, format, breaking), `generated` (`buf generate` leaves no diff, `go build`) |
| `web.yml` | web | `build` (typecheck, tests, build) |

```yaml
# .github/workflows/ci.yml of mneme-users
name: ci
on:
  push:
    branches: [main]
    tags: ["v*"]
  pull_request:
permissions:
  contents: read
  packages: write
jobs:
  ci:
    uses: aretedu/mneme-infra/.github/workflows/go.yml@ci-v1
    with:
      postgres-database: users
      image: mneme-users
    secrets: inherit
```

- the postgres service gets the database, role and password `postgres-database`,
  so the defaults of `task test:integration` (`<name>:<name>@localhost:5432/<name>`)
  work unchanged
- private `aretedu` modules are read with the org secret `GO_PRIVATE_TOKEN`
  (fine-grained token or app token, contents read on the mneme repos); the
  `image` job passes it to the build as the secret `go_private_token`
- images go to `ghcr.io/aretedu/<image>` only on a push to the default branch or
  a `v*` tag; pull requests just build. The caller has to grant `packages: write`
- the repo must allow access from other org repos: Settings → Actions → General →
  Access → "Accessible from repositories in the aretedu organization"
- releasing the templates: change, then move the tag
  (`git tag -f ci-v1 && git push -f origin ci-v1`); a breaking change gets
  `ci-v2`, and the `@ci-v1` refs to `go-setup` inside the workflows move with it

## GitHub rulesets

`github/rulesets/*.json` are applied to every repo in `github/repos.json`
through the REST API (`gh` and `jq` needed, admin rights on the repos):

```
task github:rulesets:dry            # print what would be sent
task github:rulesets                # create or update by name
task github:rulesets -- mneme-kit   # only some repos
```

- `main`: no deletion, no force push, linear history, changes through a pull
  request (no approvals required, threads resolved, squash or rebase) with the
  repo's checks from `repos.json` green; org admins may bypass
- `release-tags`: `v*` tags can not be moved or deleted (`ci-v*` tags are not
  matched, they move on purpose)
- rulesets on private repos need a paid plan of the org (Team); on Free they are
  only enforced for public repos

## notes

- images of Go services are built with the parent folder as context, because
  `mneme-kit` and `mneme-contracts` are not published yet
- new database for a service: add a role and database to `postgres/init`
  (runs only on an empty volume) and migrate jobs to `compose.yaml`
