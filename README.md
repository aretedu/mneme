## mneme - spaced repetition flashcards

## layout

- `cmd/mneme/main.go` — entrypoint, calls `app.Run`
- `internal/app` — config loading (`config.go`), dependency wiring, middleware chain, run, graceful shutdown (`app.go`)
- `internal/<module>/module.go` — module constructor, routes and the API other modules may use
- modules: `decks`, `cards` (every card belongs to one deck), `review` (SM-2 scheduling)
- modules never import each other; `internal/app` wires them through consumer-side ports
  (`bridge.go` adapts cards for review) and delete hooks:
  deleting a deck deletes its cards, deleting a card deletes its review state
- `internal/platform` — reusable utilities only, no app-specific bindings
  - `httpserver` — HTTP server lifecycle with graceful shutdown
  - `httpx` — JSON decode/encode, error-returning handlers, middleware (request id, access log, recover, secure headers)
  - `auth` — user id in context, trusted-header middleware
  - `logging` — JSON `slog` logger with context attributes
  - `postgres` — pgx pool, traced and measured with otelpgx (span and metric names are the sqlc query names)
  - `telemetry` — OpenTelemetry SDK setup: traces, metrics and logs over OTLP/HTTP
- `.sqlc.yaml`, `.mockery.yaml` — codegen configs in the project root

## auth

There is no real authentication yet. The app trusts the user id from the
`MNEME_AUTH_USER_ID_HEADER` header (`X-User-ID` by default), so it must only be
exposed behind a gateway that sets this header. Every deck, card and review
state belongs to a user; other users' data behaves as not found.

## config

| env | default |
| --- | --- |
| `MNEME_LOG_LEVEL` | `INFO` |
| `MNEME_LOG_ADD_SOURCE` | `false` |
| `MNEME_HTTP_ADDR` | `:8080` |
| `MNEME_HTTP_READ_HEADER_TIMEOUT` | `5s` |
| `MNEME_HTTP_READ_TIMEOUT` | `10s` |
| `MNEME_HTTP_WRITE_TIMEOUT` | `10s` |
| `MNEME_HTTP_IDLE_TIMEOUT` | `60s` |
| `MNEME_HTTP_SHUTDOWN_TIMEOUT` | `10s` |
| `MNEME_HTTP_MAX_HEADER_BYTES` | `16384` |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `MNEME_DECKS_DATABASE_URL` | required |
| `MNEME_DECKS_MAX_BODY_BYTES` | `65536` |
| `MNEME_CARDS_DATABASE_URL` | required |
| `MNEME_CARDS_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_DATABASE_URL` | required |
| `MNEME_REVIEW_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_NEW_CARDS_PER_DAY` | `20` |
| `MNEME_TELEMETRY_SERVICE_NAME` | `mneme` |
| `MNEME_TELEMETRY_ENVIRONMENT` | `local` |
| `MNEME_TELEMETRY_TRACES_ENDPOINT` | empty (traces off) |
| `MNEME_TELEMETRY_METRICS_ENDPOINT` | empty (metrics off) |
| `MNEME_TELEMETRY_LOGS_ENDPOINT` | empty (logs stay on stdout only) |
| `MNEME_TELEMETRY_TRACE_SAMPLE_RATIO` | `1` |
| `MNEME_TELEMETRY_METRICS_INTERVAL` | `15s` |

Each module owns its tables and its migrations table (`<module>_schema_migrations`),
so the URLs may point to one database or to separate ones.

## api

| method | path | notes |
| --- | --- | --- |
| `GET` `POST` | `/api/decks` | `{"name","description"}` |
| `GET` `PUT` `DELETE` | `/api/decks/{id}` | delete removes the deck's cards and their review states |
| `GET` | `/api/cards?deckId=` | `deckId` is optional |
| `POST` | `/api/cards` | `{"deckId","title","content"}`, unknown deck → 422 |
| `GET` `PUT` `DELETE` | `/api/cards/{id}` | `PUT` may move the card to another deck |
| `GET` | `/api/review/queue?deckId=&limit=` | due cards (oldest first), then new ones; `limit` 1..100, default 20 |
| `GET` | `/api/review/stats?deckId=&days=` | per-day reviews, again and new cards, today, retention; `days` 1..365, default 30 |
| `POST` | `/api/review/cards/{id}` | `{"grade":"again"\|"hard"\|"good"\|"easy"}` → new state |

Scheduling is SM-2: ease starts at 2.5 (min 1.3), good gives 1 → 6 → interval × ease days,
hard −0.15 ease and ×1.2, easy +0.15 ease and ×1.3, again −0.2 ease, counts a lapse
and brings the card back in 10 minutes.
Every answer is also appended to `review_log` (grade, previous and new interval, ease)
in the same transaction as the state update; deleting a card deletes its history.

"Today" is the day in the `X-Timezone` request header (IANA name, the frontend sends
the browser's zone; UTC when absent, 400 when unknown). The queue shows at most
`MNEME_REVIEW_NEW_CARDS_PER_DAY` new cards per day, counted over the cards it is built
from, and reports the rest as `newTotal`.

## observability

`task up` also starts the Victoria stack and Grafana; the app pushes everything
over OTLP/HTTP, no collector in between:

| what | where | ui |
| --- | --- | --- |
| metrics | VictoriaMetrics, `/opentelemetry/v1/metrics`, Prometheus naming | http://localhost:8428/vmui |
| logs | VictoriaLogs, `/insert/opentelemetry/v1/logs` (stdout keeps JSON logs too) | http://localhost:9428/select/vmui |
| traces | VictoriaTraces, `/insert/opentelemetry/v1/traces` | Grafana Explore |
| dashboards | Grafana, anonymous admin, dashboard `mneme` | http://localhost:3000 |

- traces: one span per request named after the route, a span per SQL query
  (named after the sqlc query), spans around queue, answer, stats and the deck
  deletion cascade; every log line carries `trace_id` and `span_id`
- metrics: `http.server.*` by route and status, `db.client.operation.duration`
  by module and query, pgx pool stats, Go runtime, and domain counters
  `mneme.review.answers{mneme.grade,mneme.new}`, `mneme.{decks,cards}.{created,deleted}`
- the dashboard lives in `infra/grafana/dashboards/mneme.json`, datasources in
  `infra/grafana/provisioning`; Grafana is bound to 127.0.0.1 and has no login,
  so it is for local use only

## commands

Requires [Task](https://taskfile.dev). `task` lists everything.

```
task up                 # postgres 18 + migrations job + app on 127.0.0.1:8080
task up:db              # postgres + migrations only, then `task run`
task down               # stop the stack (task down:volumes also drops data)
task run / task build
task test / task test:race / task test:cover
task test:integration   # against compose postgres by default
task generate           # sqlc + mockery (task tools installs them with the current Go)
task migrate:up                              # every module
task migrate:down MODULE=decks
task migrate:create MODULE=cards -- name
task lint
```

```
H='X-User-ID: 0195f4d2-8b1e-7c3a-9f00-000000000001'
curl -H "$H" -H 'Content-Type: application/json' -d '{"name":"Go"}' localhost:8080/api/decks
curl -H "$H" -H 'Content-Type: application/json' \
     -d '{"deckId":"<deck id>","title":"Q","content":"A"}' localhost:8080/api/cards
curl -H "$H" 'localhost:8080/api/review/queue?deckId=<deck id>'
curl -H "$H" -H 'Content-Type: application/json' -d '{"grade":"good"}' \
     localhost:8080/api/review/cards/<card id>
```

## frontend

`frontend/` — mneme, React + TypeScript + Vite. The dev server proxies `/api`
to `localhost:8080` (override with `MNEME_API`), so no CORS is needed. The user
id sent in `X-User-ID` is generated once and kept in `localStorage`; click it in
the header to switch users.

```
task up            # backend
task web:install
task web:dev       # http://localhost:5173
task web:test
```
