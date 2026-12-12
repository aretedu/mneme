## mneme-kit

Shared Go code of mneme services. Only infrastructure, no product logic.

| package | what |
| --- | --- |
| `service` | service bootstrap: shared config blocks (`Base` with log, HTTP, auth header, telemetry; `Client` for gRPC targets), `Load` with per-service defaults, `Run` (telemetry, signals, HTTP + gRPC + workers, closing pools and connections in reverse order), the standard middleware chain and a router that wraps routes in a middleware |
| `httpserver` | HTTP server lifecycle with timeouts and graceful shutdown |
| `httpx` | JSON decode/encode, error-returning handlers, middleware: request id, access log, recover, secure headers, tracing, route naming |
| `auth` | user id and role in context, middleware trusting the gateway's user and role headers, `IsAdmin`, `RequireAdmin` |
| `audit` | user events in each service's database: shared migrations (`audit/migrations`, table `audit_schema_migrations`), best-effort `Store.Record`, `List`, `DeleteUser`, retention janitor, actor from gRPC metadata `x-audit-actor` (`UnaryActor`, `OutgoingAdmin`), `auditgrpc` serving `mneme.audit.v1.AuditService` |
| `logging` | JSON `slog` logger: request scope (`request_id`, `user_id`, `route`), `trace_id`/`span_id`, extra handlers |
| `postgres` | pgx pool traced and measured with otelpgx, sqlc query names as span and metric names |
| `telemetry` | OpenTelemetry setup: traces, metrics, logs over OTLP/HTTP, each off when its endpoint is empty |
| `grpcx` | gRPC server and client with tracing and health |
| `images` | safe image normalization: decode JPEG/PNG/WebP with size and pixel limits, EXIF orientation, resize, re-encode without metadata |
| `objectstore` | S3-compatible object storage on the official AWS SDK: path-style addressing, unsigned streamed uploads of a known size, checksums only when the store requires them, `ErrNotFound`; tested against RustFS (`MNEME_KIT_TEST_S3_*`) |
| `pgtest` | Postgres integration tests: a throwaway schema per test with the package's migrations, skipped when the test database variable is unset |
| `fetch` | download from public https links only: private, loopback, link-local and reserved addresses are refused at dial time, redirects re-checked, size and content type limited |

```
task test / task test:race / task lint
```

Services require it as `github.com/aretedu/mneme-kit`. Until it is published
they resolve it through a `go.work` next to the repos:

```
replace github.com/aretedu/mneme-kit v0.0.0 => ./kit
```
