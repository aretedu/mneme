# Backend structure

billing, module `subscriptions` (hexagonal layout):

- `domain/plan.go` — plan ids, periods, catalog validation, upgrade rule, calendar (month length override).
- `domain/subscription.go` — quote with proration, activate, cancel, resume, schedule, renewal transitions.
- `domain/payment.go` — checkout, payment, saved method.
- `usecase/ports.go` — `Provider` (checkout, charge, webhook parsing, forget method), `Repository`, `Tx`.
- `usecase/service.go` — use cases, webhook handling, renewal worker (`RenewDue`, `Run`).
- `adapter/out/postgres` — sqlc queries; `ClaimDueSubscriptions` uses `FOR UPDATE SKIP LOCKED`.
- `adapter/out/fakepay` — fake provider (HMAC-signed webhooks, test cards, idempotent charges) and
  its simulator routes.
- `adapter/in/rest` — HTTP API.

`billing.Group.Entitlements` is read in process by `internal/mneme/bridges.go`: `storagePlans`
(drive's `Plans` port) and `aiBudget` (the assistant's daily budget). `billing.Group.DeleteUserData`
is the first step of `userData`, the account deletion hook.
