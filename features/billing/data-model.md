# Data model

Database `billing`, migrations table `subscriptions_schema_migrations`.

- `subscriptions` — one row per user who ever paid: plan, period, status (`active`, `past_due`,
  `ended`), period start and end, cancel flag, scheduled next plan, retries, next attempt, the
  renewal payment in flight.
- `payment_methods` — one saved method per user: provider, token, display label.
- `checkouts` — price, credit, amount, status (`open`, `paid`, `failed`; expired is derived), provider ref and url.
- `payments` — every charge: kind (`checkout`, `renewal`), amount, status (`pending`, `succeeded`, `failed`), failure code.

Money is `bigint` minor units with a currency code. All rows are deleted with the account.
