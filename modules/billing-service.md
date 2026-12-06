---
id: billing-service
type: module
title: billing service
summary: Plans, subscriptions, checkouts, payments and renewals behind a provider port (fake provider today); serves entitlements to drive and assistant over gRPC.
tags: [module, billing, payments, subscriptions]
related: [adr-0021-provider-neutral-billing, adr-0023-ai-budget-in-model-cost, drive-service, assistant-service, account-deletion-flow, background-jobs]
sources: [billing/README.md, billing/internal/subscriptions/usecase/service.go, billing/internal/subscriptions/domain/subscription.go, billing/internal/subscriptions/adapter/out/postgres/queries/billing.sql, billing/internal/subscriptions/adapter/out/fakepay]
status: active
confidence: verified
last_verified: 2026-12-02@0000000
---
# billing service

Responsibility: what plan a user has and getting paid for it. Module `subscriptions`. Routes,
rules and config: `billing/README.md`. Docs: `docs/features/billing`.

## Depends on / used by
- drive (quota) and assistant (daily AI budget `ai_daily_micros`) call `EntitlementService/GetEntitlements`.
- users calls `UserDataService/DeleteUserData` first on account deletion.
- The payment provider calls `POST /api/billing/webhooks/{provider}` (public route in Caddy).

## Invariants
- No subscription row means free; `ended` also means free. Limits come only from the catalog.
- Webhooks are idempotent: a paid checkout or a settled payment is never applied twice
  (`usecase/service_test.go::TestCheckoutActivatesPlan`).
- A renewal is a pending payment created in the same transaction that marks the subscription as
  renewing; the provider is called outside the transaction; stale pending payments are charged
  again with the same idempotency key (`StalePayments`).
- The overview carries `lastPayment`, the newest succeeded payment by `settled_at`; the web shows
  its date in the current-plan block. History is `GET /api/billing/payments?limit=1..100`.
- Upgrade price = new price − unused share of the current period, never below the rule that paid
  plans cost strictly more per period (checked when the catalog loads).
- Fake-only routes (`/api/billing/fake/*`) exist only when the fake provider is selected.

## Status
Built 2026-12-02, fake provider only, verified through the real Caddyfile with a test user
(checkout, declined renewal, recovery, upgrade with credit, scheduled downgrade, cancel, deletion).
Open: real provider, receipts/taxes, Grafana dashboard, GitHub repo.
