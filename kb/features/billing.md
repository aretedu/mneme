---
id: billing
type: feature
title: Billing (plans and subscriptions)
summary: Free, Plus and Pro plans for library space and a daily AI budget in model cost; checkout, renewals, cancel and downgrades; a fake provider locally, nothing on sale in production.
tags: [feature, billing, plans, subscriptions]
related: [billing-context, billing-group, adr-0021-provider-neutral-billing, adr-0023-ai-budget-in-model-cost, library, assistant-chat, adr-0035-sonnet-leads-the-chat]
sources: [internal/billing/subscriptions/module.go, internal/billing/subscriptions/usecase/service.go, internal/billing/subscriptions/usecase/ports.go::Provider, internal/billing/subscriptions/domain/subscription.go, internal/billing/subscriptions/adapter/out/fakepay/fakepay.go, internal/billing/subscriptions/adapter/out/nopay/nopay.go, internal/billing/billing.go, internal/billing/README.md, internal/mneme/bridges.go::storagePlans, internal/assistant/assistant.go, web/src/components/BillingPage.tsx, web/src/components/FakeCheckoutPage.tsx]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
---
# Billing (plans and subscriptions)

Paid plans give more library space and a larger daily AI budget. People pick Plus or Pro, monthly or
yearly, pay on a checkout page and get the new limits at once. Renewals, failed payments, upgrades,
downgrades and cancellation are handled by billing; a fake provider simulates payments. How files
and AI use are counted is in [library](library.md) and [assistant-chat](assistant-chat.md).
Status: built 2026-12-02 with the fake provider only; no real money, invoices or taxes. Since
2026-12-17 production runs provider `none`: plans are shown but cannot be bought.

## Rules

- Plans (`internal/billing/README.md`, configurable): Free 128 MiB and $0.25 AI a day; Plus 2 GiB,
  $1, $1 a month or $10 a year; Pro 10 GiB, $3, $5 or $50 (AI amounts since 2026-12-17,
  [ADR-0035](../decisions/ADR-0035-sonnet-leads-the-chat.md)).
- AI is metered as model cost in micro-dollars per day, one budget for the person
  ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md)); people see only the percent.
- Provider-neutral: a provider runs checkout, charges a saved method and sends webhooks; billing
  keeps plans and states ([ADR-0021](../decisions/ADR-0021-provider-neutral-billing.md)). No provider is chosen yet.
- Provider `none` refuses checkouts and webhooks; bought plans run out at the period end, because a
  method is charged only by the provider that saved it; admin grants still work.
- Downgrades never delete files; an over-quota library only blocks uploads.
- Prices and limits are configuration; money is minor units with a currency.
- Status rules and the renewal state machine: [billing-context](../domain/billing-context.md).

## Flows

1. «підписка» in the account menu (`/billing`) loads plans, the subscription, the last succeeded
   payment and the history (20 rows, «показати ще» up to 100).
2. «оформити» / «перейти й доплатити» → `POST /api/billing/checkouts`: billing quotes the price
   (minus unused days on an upgrade), asks the provider for a checkout, returns its `url`.
3. With the fake provider the url is `/billing/fake-checkout/{id}`: the user enters a test card; the
   simulator signs a webhook body and hands it to billing like a real webhook.
4. `checkout.paid` → one transaction: checkout paid, payment row, saved method, subscription active
   from now. Repeated webhooks change nothing.
5. The page returns to `/billing?checkout={id}` and polls the checkout.
6. drive and assistant read entitlements on each upload or AI request, so limits change at once.
7. At period end the renewal worker charges the saved method; failure → `past_due` with retries
   after 1, 3 and 5 days and «оплатити зараз»; after the last failure the plan ends.
8. Cancel keeps the plan until the period end; a scheduled downgrade applies at renewal.
9. Account deletion runs the billing hook first, so no renewal runs after it.

## Entry points

- `internal/billing/subscriptions/usecase/service.go`: checkouts, webhooks, renewals, entitlements;
  the `Provider` port in `usecase/ports.go`; pricing, proration and transitions in `domain/subscription.go`.
- `adapter/out/fakepay/fakepay.go`: the fake provider with test cards.
- `internal/billing/billing.go` `Group.Entitlements`, read through `bridges.go::storagePlans` and
  `internal/assistant/assistant.go` (`plans`).
- Web: `BillingPage.tsx`, `FakeCheckoutPage.tsx`.

## Integration

- drive and assistant ← `Entitlements` through `internal/mneme/bridges.go`.
- users ← `DeleteUserData`, first step of account deletion.
- payment provider → `POST /api/billing/webhooks/{provider}`, routed by Caddy without auth.
- admin → grant a plan until a date (no charge, no renewal), cancel, end now (`internal/mneme/adminbilling.go`).

## Gotchas

- Billing down: drive uses `MNEME_FILES_DEFAULT_QUOTA_BYTES`, assistant `MNEME_USAGE_DAILY_MICROS`,
  so paying users get free limits instead of errors (logged `plan ... unavailable`).
- A chat message costs about $0.001–0.007 with Haiku and $0.02–0.06 when Sonnet takes it
  (2026-12-17); the $5 total covers about twenty people at the free cap. A month at the paid caps now costs more than the plan price; revisit prices before real
  payments. Tune `MNEME_SUBSCRIPTIONS_*_AI_DAILY_MICROS` from `ai usage charged` logs.
- A renewal that succeeds after a checkout replaced the subscription is logged
  (`renewal succeeded for a subscription that moved on`) and must be refunded by hand.
- Account deletion deletes payment rows; tax rules may require keeping them. Decide before production.
- Test renewals with `MNEME_BILLING_MONTH_LENGTH=5m` in `infra/.env` or «завершити період зараз».
