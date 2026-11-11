## mneme-cards

Flashcards with spaced repetition for the mneme platform: decks, cards and SM-2 review.
One service, three modules. Shared Go code lives in
[mneme-kit](../kit), the local stack (postgres, gateway, observability) in [mneme-infra](../infra),
the UI in [mneme-web](../web).

## layout

- `cmd/cards/main.go` — entrypoint, calls `app.Run`
- `internal/app` — config loading (`config.go`), dependency wiring, middleware chain, run, graceful shutdown (`app.go`)
- `internal/<module>/module.go` — module constructor, routes and the API other modules may use
- modules: `decks`, `cards` (every card belongs to one deck), `review` (SM-2 scheduling)
- modules never import each other; `internal/app` wires them through consumer-side ports
  (`bridge.go` adapts cards for review) and delete hooks:
  deleting a deck deletes its cards, deleting a card deletes its review state
- infrastructure code (http server, middleware, auth header, logging, postgres, telemetry) comes from `mneme-kit`
- `.sqlc.yaml`, `.mockery.yaml` — codegen configs in the project root

## auth

Sign-in lives in mneme-users. The service trusts the user id from the `MNEME_AUTH_USER_ID_HEADER` header
(`X-User-ID` by default). It must only be reachable through the gateway in
`mneme-infra`, which is the only place that sets this header. Every deck, card and review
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
| `MNEME_GRPC_ADDR` | `:9090` |
| `MNEME_GRPC_SHUTDOWN_TIMEOUT` | `10s` |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `MNEME_DECKS_DATABASE_URL` | required |
| `MNEME_DECKS_MAX_BODY_BYTES` | `65536` |
| `MNEME_CARDS_DATABASE_URL` | required |
| `MNEME_CARDS_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_DATABASE_URL` | required |
| `MNEME_REVIEW_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_NEW_CARDS_PER_DAY` | `20` |
| `MNEME_TELEMETRY_SERVICE_NAME` | `mneme-cards` |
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

## grpc

`mneme.cards.v1.UserDataService/DeleteUserData` (from mneme-contracts) deletes
all decks of a user through the usual cascade (cards, review states, review log);
mneme-users calls it when an account is deleted. Standard gRPC health service included.

## observability

Traces, metrics and logs are pushed over OTLP/HTTP when the
`MNEME_TELEMETRY_*_ENDPOINT` variables are set (the infra stack sets them):

- traces: a span per request named after the route, a span per SQL query
  (named after the sqlc query), spans around queue, answer, stats and the deck
  deletion cascade; every log line carries `trace_id` and `span_id`
- metrics: `http.server.*` by route and status, `db.client.operation.duration`
  by module and query, pgx pool stats, Go runtime, and domain counters
  `mneme.review.answers{mneme.grade,mneme.new}`, `mneme.{decks,cards}.{created,deleted}`

## development

Requires [Task](https://taskfile.dev) and sibling checkouts of `mneme-kit` and
`mneme-contracts`: until they are published, `../go.work` (outside every repo)
points the modules at them, and the image is built with the parent folder as context.

```
../go.work:
  go 1.27.3
  use (./cards ./contracts ./kit ./users)
  replace github.com/aretedu/mneme-kit v0.0.0 => ./kit
  replace github.com/aretedu/mneme-contracts v0.0.0 => ./contracts
```

```
task test / task test:race / task lint
task generate           # sqlc + mockery
task run                # against the infra postgres, on 127.0.0.1:8081
task test:integration   # against the infra postgres
task docker:build
task migrate:create MODULE=cards -- name
```

The stack itself (database, migrations, gateway, Grafana) is started from `mneme-infra`.
