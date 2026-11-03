## mneme - anki cards

## layout

- `cmd/anki/main.go` — entrypoint, calls `app.Run`
- `internal/app` — config loading (`config.go`), dependency wiring, middleware chain, run, graceful shutdown (`app.go`)
- `internal/<module>/module.go` — module constructor and routes
- `internal/platform` — reusable utilities only, no app-specific bindings
  - `httpserver` — HTTP server lifecycle with graceful shutdown
  - `httpx` — JSON decode/encode, error-returning handlers, middleware (request id, access log, recover, secure headers)
  - `auth` — user id in context, trusted-header middleware
  - `logging` — JSON `slog` logger with context attributes
  - `postgres` — pgx pool
- `.sqlc.yaml`, `.mockery.yaml` — codegen configs in the project root

## auth

There is no real authentication yet. The app trusts the user id from the
`ANKI_AUTH_USER_ID_HEADER` header (`X-User-ID` by default), so it must only be
exposed behind a gateway that sets this header. Every card belongs to a user;
other users' cards behave as not found.

## config

| env | default |
| --- | --- |
| `ANKI_LOG_LEVEL` | `INFO` |
| `ANKI_LOG_ADD_SOURCE` | `false` |
| `ANKI_HTTP_ADDR` | `:8080` |
| `ANKI_HTTP_READ_HEADER_TIMEOUT` | `5s` |
| `ANKI_HTTP_READ_TIMEOUT` | `10s` |
| `ANKI_HTTP_WRITE_TIMEOUT` | `10s` |
| `ANKI_HTTP_IDLE_TIMEOUT` | `60s` |
| `ANKI_HTTP_SHUTDOWN_TIMEOUT` | `10s` |
| `ANKI_HTTP_MAX_HEADER_BYTES` | `16384` |
| `ANKI_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `ANKI_CARDS_DATABASE_URL` | required |
| `ANKI_CARDS_MAX_BODY_BYTES` | `65536` |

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
task migrate:up / task migrate:down / task migrate:create -- name
task lint
```

```
curl -H 'X-User-ID: 0195f4d2-8b1e-7c3a-9f00-000000000001' \
     -H 'Content-Type: application/json' \
     -d '{"title":"Q","content":"A"}' localhost:8080/api/cards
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
