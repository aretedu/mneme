---
id: adr-0021-provider-neutral-billing
type: adr
title: Billing owns subscriptions; payment providers are adapters
summary: A billing service keeps plans, subscription states and renewals itself; a provider only runs checkout, charges a saved method and sends webhooks. A fake provider stands in until a real one is chosen.
tags: [decision, billing, payments, subscriptions]
related: [billing-service, drive-service, assistant-service, account-deletion-flow, adr-0007-drive-owns-files-and-quotas]
sources: [billing/internal/subscriptions/usecase/ports.go::Provider, billing/internal/subscriptions/domain/subscription.go, billing/internal/subscriptions/adapter/out/fakepay/fakepay.go, contracts/proto/mneme/billing/v1/billing.proto, docs/features/billing/FEATURE.md]
status: active
confidence: verified
last_verified: 2026-12-02@0000000
decision: accepted
---
# ADR-0021: Billing owns subscriptions; payment providers are adapters

Date: 2026-12-02 · Decision: accepted · Deciders: project owner

## Context
The owner wants paid plans with more storage and more AI usage, wants to test with virtual
payments first and has not chosen a provider (no prior experience). Stripe keeps subscriptions on
its side; Ukrainian providers (LiqPay, WayForPay, monobank) only tokenize a card and charge it on
request. One design must work with both.

## Decision
- New repo and service `billing`, module `subscriptions`, database `billing`.
- billing keeps the state machine (`active`, `past_due`, `ended`), period dates, scheduled changes,
  proration and the renewal worker (rows claimed with `FOR UPDATE SKIP LOCKED`). The provider port
  is only `CreateCheckout`, `Charge` (payment id as idempotency key), `ParseWebhook`, `ForgetMethod`.
- First adapter `fakepay`: HMAC-signed webhooks, test cards that pay, decline, or decline renewals;
  its simulator page goes through the same webhook handling as a real provider would.
- Plans fixed in code as ids free/plus/pro; prices and limits are env (USD cents): Plus $1/$10,
  Pro $5/$50; 2 GiB / 10 GiB; AI daily limits ×3 / ×10 of free.
- AI usage = daily request counts (owner's choice over credits or tokens).
- drive and assistant pull limits over gRPC `EntitlementService` on each use and fall back to
  their own defaults when billing is unreachable (degrade to free, never fail).
- Upgrades are charged now with the unused share credited; downgrades wait for the period end;
  downgrades never delete files.

## Consequences
- A real provider is one adapter plus a gateway-routed webhook; the rest stays.
- Account deletion deletes billing rows first; whether tax rules require keeping payment records
  is open before production.
- No invoices, taxes or refunds UI yet.
