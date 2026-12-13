# mneme

Flash cards with spaced repetition, a deck registry, personal file storage,
plans and an AI assistant. One repository, one Go module
(`github.com/aretedu/mneme`) and one binary: a modular monolith behind a Caddy
gateway, with a React UI and one Postgres database.

## Layout

```
cmd/mneme/          the binary: runs the app, or `mneme admin grant|revoke <email|id>`
internal/
  mneme/            root config, one pool per schema, cross-group adapters, root router
  users/            accounts, Google sign-in, sessions, OAuth and tokens for agents
  cards/            decks, folders, cards, plugins, review, registry, import/export
  drive/            files and quotas, the only S3 client
  billing/          plans, subscriptions, payments, entitlements
  assistant/        MCP server, SKILL.md, assistant chat, AI usage
  admin/            admin console and its journal
kit/                shared infrastructure: bootstrap, HTTP, Postgres, telemetry, S3, audit, AI clients
web/                React + TypeScript + Vite UI
infra/              compose stack, gateway, Postgres provisioning and migrations, observability, seeds
test/decks/         sample decks for manual testing
docs/               feature docs: what each feature does and where it lives
kb/                 knowledge base: decisions, invariants, patterns, gotchas
attic/              audio and poetry, shelved since 2026-12-12; not built
```

Each group is `internal/<group>/<group>.go` (config, wiring, handler, workers,
`DeleteUserData`) plus modules `internal/<group>/<module>/` in a hexagonal layout.
Modules and groups never import each other; a group declares the ports it needs
and `internal/mneme` implements them over the other groups. Each group has its own
schema in the `mneme` database. Group READMEs (`internal/<group>/README.md`) hold
API tables and group settings; `docs/README.md` lists the features.

## Run

```
cp infra/.env.example infra/.env   # then set MNEME_GOOGLE_CLIENT_ID and _SECRET
task infra:up                      # the whole stack on http://localhost
```

| task | what |
| --- | --- |
| `task run` | the app on 127.0.0.1:8080 against the stack's Postgres and RustFS |
| `task build` | `bin/mneme` |
| `task test` / `task test:integration` | unit tests / Postgres tests against the stack's database |
| `task lint` | golangci-lint with the root `.golangci.yaml` |
| `task generate` | sqlc and mockery |
| `task migrate:create DIR=internal/<group>/<module> -- <name>` | a new migration |
| `task eval` | assistant evals against the real Jev (costs money) |
| `task web` | the UI dev server with hot reload |
| `task infra:<task>` | stack tasks, see `infra/README.md` |

## Shared config

Every setting is an environment variable with the `MNEME_` prefix. Group
settings are listed in the group READMEs; these are shared:

| env | default |
| --- | --- |
| `MNEME_DATABASE_URL` | required; one database, each group connects with its schema as `search_path` |
| `MNEME_HTTP_ADDR` | `:8080` |
| `MNEME_HTTP_READ_HEADER_TIMEOUT` / `_READ_TIMEOUT` / `_WRITE_TIMEOUT` / `_IDLE_TIMEOUT` / `_SHUTDOWN_TIMEOUT` | `5s` / `15s` / `120s` / `60s` / `15s` |
| `MNEME_HTTP_MAX_HEADER_BYTES` | `16384` |
| `MNEME_AUTH_USER_ID_HEADER` / `_ROLE_HEADER` | `X-User-ID` / `X-User-Role`, set only by the gateway |
| `MNEME_AUDIT_RETENTION` / `_PURGE_EVERY` | `8760h` / `24h` |
| `MNEME_LOG_LEVEL` / `_ADD_SOURCE` | `INFO` / `false` |
| `MNEME_TELEMETRY_SERVICE_NAME` / `_ENVIRONMENT` | `mneme` / `local` |
| `MNEME_TELEMETRY_TRACES_ENDPOINT` / `_METRICS_ENDPOINT` / `_LOGS_ENDPOINT` | empty: that signal is off (logs stay on stdout) |
| `MNEME_TELEMETRY_TRACE_SAMPLE_RATIO` / `_METRICS_INTERVAL` | `1` / `15s` |
