---
id: billing-group
type: module
title: billing group
summary: Plans, subscriptions, checkouts, payments and renewals behind a provider port (fake locally, none in production); gives entitlements to drive and assistant in process.
tags: [module, billing, payments, subscriptions]
related: [adr-0021-provider-neutral-billing, adr-0023-ai-budget-in-model-cost, drive-group, assistant-group, account-deletion-flow, background-jobs]
sources: [internal/billing/README.md, internal/billing/subscriptions/usecase/service.go, internal/billing/subscriptions/domain/subscription.go, internal/billing/subscriptions/adapter/out/postgres/queries/billing.sql, internal/billing/subscriptions/adapter/out/fakepay]
status: active
confidence: verified
last_verified: 2026-12-17@dae91bb
---
# billing group

Responsibility: what plan a user has and getting paid for it. Module `subscriptions`. Routes,
rules and config: `internal/billing/README.md`. Feature: [billing](../features/billing.md).

## Depends on / used by
- drive (quota) and assistant (daily AI budget) read `billing.Group.Entitlements` through
  `internal/mneme/bridges.go` (`storagePlans`, `aiBudget`).
- The account deletion chain calls `DeleteUserData` first, so no renewal is charged later.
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
- Fake-only routes (`/api/billing/fake/*`) exist only when the fake provider is selected; the default
  provider `none` sells nothing.

## Status
Built 2026-12-02, fake provider only, verified through the real Caddyfile with a test user
(checkout, declined renewal, recovery, upgrade with credit, scheduled downgrade, cancel, deletion).
Open: real provider, receipts/taxes, Grafana dashboard.
