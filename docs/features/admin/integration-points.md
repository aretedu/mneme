# Integration points

- Caddy `(admin_only)` → `mneme:8080/auth/admin`, then `mneme:8080` for `/api/admin/*`.
- `console/usecase.Sources` ← admin, implemented in `internal/mneme/admin*.go` over users, cards,
  drive, billing, assistant and each group's audit store.
- Actor in the context (`audit.AsAdmin`, `audit.WithActor` with `agent:<token id>` or
  `agent:assistant`) → the group's audit events.
- Gateway header `X-Agent-Token` → assistant MCP tool events name the token.
- CLI `mneme admin grant|revoke` ← `task infra:admin:grant` / `task infra:admin:revoke`.
