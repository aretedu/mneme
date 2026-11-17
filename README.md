## mneme-kit

Shared Go code of mneme services. Only infrastructure, no product logic.

| package | what |
| --- | --- |
| `httpserver` | HTTP server lifecycle with timeouts and graceful shutdown |
| `httpx` | JSON decode/encode, error-returning handlers, middleware: request id, access log, recover, secure headers, tracing, route naming |
| `auth` | user id in context, middleware trusting the gateway's user header |
| `logging` | JSON `slog` logger: request scope (`request_id`, `user_id`, `route`), `trace_id`/`span_id`, extra handlers |
| `postgres` | pgx pool traced and measured with otelpgx, sqlc query names as span and metric names |
| `telemetry` | OpenTelemetry setup: traces, metrics, logs over OTLP/HTTP, each off when its endpoint is empty |
| `grpcx` | gRPC server and client with tracing and health |
| `images` | safe image normalization: decode JPEG/PNG/WebP with size and pixel limits, EXIF orientation, resize, re-encode without metadata |
| `fetch` | download from public https links only: private, loopback, link-local and reserved addresses are refused at dial time, redirects re-checked, size and content type limited |

```
task test / task test:race / task lint
```

Services require it as `github.com/aretedu/mneme-kit`. Until it is published
they resolve it through a `go.work` next to the repos:

```
replace github.com/aretedu/mneme-kit v0.0.0 => ./kit
```
