# Backend structure

admin service (hexagonal layout):

- `internal/console/usecase/service.go` — sections; `gather` runs upstream calls in parallel with
  a timeout each and sorts errors into `unavailable` or a translated error.
- `internal/console/usecase/events.go` — merges `ListEvents` of all services by `(at, id)` desc.
- `internal/console/usecase/actions.go` — action table, reason and confirm rules, journal begin and finish.
- `internal/console/adapter/in/rest` — routes behind `auth.RequireAdmin`, protojson parts.
- `internal/journal` — sqlc queries for `admin_actions` and `admin_views`, view cleanup worker.
- `internal/app` — dials the five services, mounts the console, no gRPC server.

Each service has `internal/app/admin.go` with its `AdminService` and registers
`auditgrpc.Register` with its audit store. The audit store and janitor come from `kit/audit`;
the actor interceptor is `audit.UnaryActor`.
