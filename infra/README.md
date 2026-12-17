## infra

Local stack of the mneme app. Run the tasks from the repo root with the `infra:`
prefix (the root Taskfile includes this one), or from this folder without it.

```
task infra:up         # build and start everything
task infra:down
task infra:logs -- mneme gateway
task infra:psql:mneme # psql as role mneme; schemas users, cards, drive, billing, assistant, admin
task infra:admin:grant -- you@example.com   # make an account an admin (admin:revoke takes it away)
task infra:down:volumes
task infra:seed       # demo decks in the registry, author "mneme"
```

Then open http://localhost: the gateway serves the built UI and the API on one origin.

| service | address | notes |
| --- | --- | --- |
| gateway (Caddy) | http://localhost | the UI (built from `../web` into the gateway image) and the only entry to the app |
| mneme | `mneme:8080` inside the network | the app, built from the root `Dockerfile`; publishes no port |
| postgres | localhost:5432 | database `mneme`, role `mneme` (password `mneme`), a schema per group (`users`, `cards`, `drive`, `billing`, `assistant`, `admin`); superuser `postgres`. `postgres-provision` creates the role, database and schemas if missing on every start (`postgres/provision.sql`) |
| migrate | — | `postgres/migrate.sh`: every module into its group schema with its own `<module>_schema_migrations` table, plus the shared `audit_events` from `../kit/audit/migrations` in every schema except `admin` |
| VictoriaMetrics | http://localhost:8428/vmui | OTLP metrics from the app, scrapes the gateway and the Victoria backends |
| VictoriaLogs | http://localhost:9428/select/vmui | OTLP logs |
| VictoriaTraces | http://localhost:10428 | OTLP traces from the app and the gateway, read through Grafana |
| oidc | http://oidc.localhost:8090 | mock OIDC provider in place of Google, page `oidc/login.html` (see sign-in locally) |
| RustFS | localhost:9000, console http://localhost:9001 | S3 storage, used only by the drive group (bucket `mneme-drive`, `rustfs:9000` inside the network), keys from `MNEME_STORAGE_*` in `.env` |
| Grafana | http://localhost:3000 | anonymous admin, dashboards «mneme · cards» and «mneme · users» |

## gateway

Every route goes to the one app (`mneme:8080`); the group named below handles it.

- `/auth/google/{login,callback}`, `/auth/logout`, `/auth/status` → users, public
- `/api/users/*` → users, `/api/{cards,decks,review,registry}*` → cards,
  `/api/drive/*` → drive,
  `/api/billing/*` → billing, all behind
  `forward_auth` to `/auth/session`: the session cookie is checked,
  writes from a foreign `Origin` are refused, and the user id is passed on as
  `X-User-ID` and the account role as `X-User-Role`; client-sent `X-User-ID`
  and `X-User-Role` are always stripped first
- `/api/admin/*` → admin behind `forward_auth` to `/auth/admin`: like
  `/auth/session`, but anyone whose role is not `admin` gets `403`
- `/.well-known/oauth-*`, `/oauth/{register,authorize,token,revoke}` → users,
  public (the OAuth server for MCP clients)
- `/mcp` → assistant behind `forward_auth` to `/auth/agent`: the bearer
  token (OAuth or personal) is checked and the user and scope are passed on as
  `X-User-ID` and `X-Agent-Scope`; a failed check returns the `401` with
  `WWW-Authenticate` so MCP clients start the OAuth flow; client-sent
  `X-Agent-*` headers are stripped first
- `/api/billing/webhooks/*` → billing, public: payment providers sign the body, billing verifies it
- `/skill/*` → assistant, public; `/api/assistant/*` → assistant behind the session
- `/auth/session` and `/auth/agent` themselves are not routed; the app publishes no port
- everything else is the UI: `/assets/*` (hashed names) with a one-year
  immutable cache and a real 404 when missing, every other path falls back to
  `index.html` with `no-cache` and a strict CSP (`'self'` only, avatars from https)
- every request gets a gateway span, so one trace covers the session check and
  the app call; Caddy exports it over OTLP/HTTP (`OTEL_*` env)

## sign-in locally

No Google client is needed. The `oidc` service (mock-oauth2-server, `http://oidc.localhost:8090/google`)
stands in for Google: «Увійти через Google» opens a local page with «Власник», «Олена», «Тарас» or any
latin name, and the same name always opens the same account (subject `local-<name>`, email
`<name>@mneme.local`). The whole real flow runs: state, PKCE, nonce, session cookie, `forward_auth`.
Browsers and curl resolve `*.localhost` to 127.0.0.1; inside Docker the service carries the network
alias `oidc.localhost`, so the app reaches the same issuer URL.

```
task infra:accounts                          # accounts with their subjects; type a subject on the page to enter it
task infra:admin:grant -- owner@mneme.local  # admin pages for «Власник»
task smoke                                   # curl walk through sign-in, decks, photos, registry, review, deletion
```

Settings come from `.env` (ignored by git, see `.env.example`); none is required:

| variable | default |
| --- | --- |
| `MNEME_JEV_API_KEY` | empty: the assistant chat is off; a TypeSafe AI key turns on message classification |
| `MNEME_ANTHROPIC_API_KEY` | empty: the chat still triages and escalates but cannot act on decks; an Anthropic key lets it create and edit decks and cards |
| `MNEME_CONCIERGE_WEBHOOK_URL` | optional; posts a link to each new report, never the user's text |
| `MNEME_BILLING_FAKE_SECRET` | `mneme-local-fake-payments`: HMAC key of the fake payment provider's webhooks |
| `MNEME_BILLING_MONTH_LENGTH` | `0s` (calendar month); e.g. `5m` makes billing periods short to test renewals |

Working on the UI with hot reload: `task web` from the repo root (or `task dev` in `../web`) proxies
to the gateway. Sign in on http://localhost once: the session cookie is not bound to the port, and the
Vite proxy rewrites `Origin`, so writes from :5173 pass.

## CI and deploy

`.github/workflows/ci.yaml` runs on every pull request to `main`: `lint` (golangci-lint, format,
`go mod tidy`), `generated` (sqlc and mockery output committed), `vuln` (govulncheck, `npm audit`),
`test` (race), `integration` (Postgres service), `web` (type check, tests, build), `images` (app,
gateway and migrate for `linux/arm64`), `smoke` (this stack plus `test/smoke/smoke.sh`), `infra`
(actionlint, shellcheck, tofu fmt and validate, `docker compose config`) and `plan` (read-only
`tofu plan` of production, same-repo pull requests only). `required` fails when any of them did not
pass; the ruleset requires only it.

`.github/workflows/deploy.yaml` deploys merges into `main` to AWS, except those that
only touch docs, the kb, tests or the local stack; see `aws/README.md`.

## GitHub rulesets

`github/rulesets/*.json` are applied to the repos in `github/repos.json` (only
`mneme`) through the REST API (`gh` and `jq` needed, admin rights on the repo):

```
task infra:github:rulesets:dry   # print what would be sent
task infra:github:rulesets       # create or update by name
```

- `main`: no deletion, no force push, linear history, changes through a pull
  request (no approvals required, threads resolved, squash or rebase) with the
  checks from `repos.json` green on a branch that is up to date; nobody may bypass
- `release-tags`: `v*` tags can not be moved or deleted
- rulesets on private repos need a paid plan of the org (Team); on Free they are
  only enforced for public repos

## notes

- a new group schema: add it to `postgres/provision.sql` and a `run` line per module to
  `postgres/migrate.sh`; both are safe to re-run on old volumes
