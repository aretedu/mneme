# Integration points

- `billing.Group.Entitlements` ← drive (upload, usage) and assistant (chat), through `internal/mneme/bridges.go`.
- `billing.Group.DeleteUserData` ← users, first step of the deletion hook.
- HTTP `POST /api/billing/webhooks/{provider}` ← payment provider, routed by Caddy without auth.
- Provider port `usecase.Provider` → today `fakepay`; a real provider is a new adapter.
