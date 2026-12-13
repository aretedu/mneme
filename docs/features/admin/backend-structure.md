# Backend structure

admin group (hexagonal layout):

- `internal/admin/console/usecase/ports.go` — `Sources`: `Users`, `Cards`, `Drive`, `Billing`, `Assistant`
  and `Events` per group; Go types in `types.go` keep the JSON the web expects.
- `internal/admin/console/usecase/service.go` — sections; `gather` runs calls in parallel and sorts
  errors into `unavailable` or a translated error (not found, invalid, conflict).
- `internal/admin/console/usecase/events.go` — merges the events of all groups by `(at, id)` desc.
- `internal/admin/console/usecase/actions.go` — action table, reason and confirm rules, journal begin and finish.
- `internal/admin/console/adapter/in/rest` — routes behind `auth.RequireAdmin`, JSON parts.
- `internal/admin/journal` — sqlc queries for `admin_actions` and `admin_views`, view cleanup worker.
- `internal/admin/admin.go` — builds the console and journal from `Sources` given by `internal/mneme`.

`internal/mneme/admin*.go` implement the ports over each group's services and audit store.
The audit store and janitor come from `kit/audit`; every call runs with `audit.AsAdmin`, so the
groups' events name the admin.
