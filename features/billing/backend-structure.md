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
- `adapter/in/rest`, `adapter/in/grpc` — HTTP API and gRPC servers.

drive: `internal/files/adapter/out/billing` (Plans port). assistant: `internal/app/billing.go`
(allowance functions for editor and concierge). users: `billingData` hook in `internal/app/bridge.go`.
