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
| `ai` | provider-neutral model interfaces `Classifier`, `Agent`, `Generator` with token usage on every outcome, shared errors `ErrBusy`, `ErrRefused`, `ErrUnusable`, `ErrRequest`; adapters `ai/jev` (Jev by TypeSafe AI: choice, yes/no and score questions with probabilities, one retry on 429/503/529), `ai/claude` (Messages API through the official SDK: manual tool loop with a step limit, refusal and token-limit stops, cached system prompt, streamed `Generate` with structured-output schemas; default `claude-haiku-5-5`), `ai/gemini` (`generateContent` with an optional response schema), `ai/aitest` (scripted fakes, so no test needs a key) |
| `fetch` | download from public https links only: private, loopback, link-local and reserved addresses are refused at dial time, redirects re-checked, size and content type limited |

### ai errors

| error | meaning | caller should |
| --- | --- | --- |
| `ErrBusy` | 429, 503, 529 or timeout | tell the person to retry later; do not count against their limit |
| `ErrRefused` | the provider declined (safety) | answer without the model |
| `ErrUnusable` | the answer could not be parsed or misses fields | treat as a failed call |
| `ErrRequest` | 400/413/422: our request is wrong | log; it is a bug on our side |

### providers and data

- Jev: hosted in the US, early access, $0.042 per 1M input tokens. TypeSafe does not train on inputs but may keep derived telemetry; its terms forbid training models on Jev outputs. Pin a versioned model (`jev-1.14.0`, still the newest on 2026-12-06), not `jev-latest`. The model leans toward the first option of a choice: callers that care ask the same question twice with reversed options. Questions in one request run in parallel, so many small questions cost little time; set thresholds on probabilities, not on `confidence`; never use Jev to generate text, count or compare dates. Jev does not treat input as hostile: injected text can move its answers.
- Claude: Messages API; thinking blocks stay inside one `Run`, history between runs is passed as text.
- Gemini: the free tier may use requests to improve Google's models.

```
task test / task test:race / task lint
```

Services require it as `github.com/aretedu/mneme-kit`. Until it is published
they resolve it through a `go.work` next to the repos:

```
replace github.com/aretedu/mneme-kit v0.0.0 => ./kit
```
