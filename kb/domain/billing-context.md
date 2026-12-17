---
id: billing-context
type: architecture
title: Billing bounded context
summary: DDD canvas of billing (supporting, payments generic): aggregates Subscription with its state machine, Checkout, Payment, saved Method; plan catalog as values; entitlements for drive and assistant.
tags: [architecture, ddd, billing, aggregates]
related: [context-map, glossary, billing-group, adr-0021-provider-neutral-billing, adr-0023-ai-budget-in-model-cost]
sources: [internal/billing/subscriptions/domain/subscription.go, internal/billing/subscriptions/domain/plan.go, internal/billing/subscriptions/domain/payment.go, internal/billing/subscriptions/usecase/ports.go, internal/billing/README.md]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Billing bounded context

Purpose: decide what plan a person has and what it allows. Subdomain: plans and entitlements
(supporting); taking money is generic and left to a provider ([ADR-0021](../decisions/ADR-0021-provider-neutral-billing.md)).
Code `internal/billing`, schema `billing`. Module wiring: [billing-group](../modules/billing-group.md).
Feature: [billing](../features/billing.md).

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Subscription | `Subscription` per user | status `active`, `past_due` or `ended`; no row means Free; `active` and `past_due` give the paid plan; `NextPlan`/`NextPeriod` apply at the period end; cancel keeps the plan until the period end | user, the renewing payment |
| Checkout | `Checkout` | `open` → `paid`, `failed` or `expired` | user |
| Payment | `Payment` | kind `checkout` or `renewal`; `pending` → `succeeded` or `failed`; its id is the idempotency key at the provider | user, checkout |
| Payment method | `Method` | the provider's token for a saved method, never card data | user |

Values: `Plan` (`free`, `plus`, `pro`) with `Limits` (`StorageBytes`, `AIDailyMicros`) and prices
per `Period` (`month`, `year`); `Money` (amount and currency); `Quote` (price, credit, amount).

## Policies

- Renewal worker at `period_end`: create a pending payment, charge the saved method, settle.
  Failure → `past_due`, retries after 1, 3 and 5 days, then `ended`.
- A checkout of any paid plan while `past_due` recovers the subscription; cancel while `past_due` ends it now.
- Downgrades and shorter periods are scheduled for the period end.

## Events

| event | direction | mechanism |
|---|---|---|
| checkout paid or failed | handled | provider webhook at `/api/billing/webhooks/*`; `checkout.paid` updates checkout, payment, method and subscription in one transaction, repeats change nothing |
| renewal succeeded or failed | raised inside | renewal worker changes the subscription row |
| plan changed | not published | drive and assistant read entitlements on every check |
| account deleted | handled | `DeleteUserData`, first, so no later renewal is charged |

## Communication

- In: REST `/api/billing/*`, webhooks, entitlements for drive and assistant, deletion hook, admin port.
- Out: the `Provider` port (`fake` locally, `none` in production until a real one is chosen).
