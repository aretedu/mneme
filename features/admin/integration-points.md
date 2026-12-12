# Integration points

- Caddy `(admin_only)` → `users:8080/auth/admin`, then `admin:8080` for `/api/admin/*`.
- gRPC `mneme.<svc>.v1.AdminService` and `mneme.audit.v1.AuditService/ListEvents` ← admin, for
  users, cards, drive, billing, assistant.
- gRPC metadata `x-audit-actor` (`admin:<id>`, `agent:<token id>`, `agent:assistant`) → the
  service's audit events.
- Gateway header `X-Agent-Token` → assistant MCP tool events name the token.
- CLI `mneme-users admin grant|revoke` ← `task admin:grant` / `task admin:revoke` in infra.
