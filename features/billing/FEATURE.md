# Billing

Paid plans for more library space and more AI requests a day. Users pick Plus or Pro, monthly or
yearly, pay on a checkout page and get the new limits at once. Renewals, failed payments,
upgrades, downgrades and cancellation are handled by the billing service. Payments are simulated
by a fake provider until a real one is chosen.

## Scope

- plan catalog and the page «підписка» (account menu)
- checkout, the fake checkout page with test cards, webhooks
- renewals, retries, past due, cancel and resume, scheduled plan changes, proration on upgrade
- entitlements for drive (quota) and assistant (one daily AI budget in micro-dollars of model cost)

Not here: how files and AI requests are counted ([library](../library/FEATURE.md),
[editor-assistant](../editor-assistant/FEATURE.md), [assistant-chat](../assistant-chat/FEATURE.md)).

## Status

Built 2026-12-02 with the fake provider only. No real money, no invoices or taxes yet.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
