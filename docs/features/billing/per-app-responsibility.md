# Per-app responsibility

| part | responsibility |
|---|---|
| billing | plans, subscriptions, checkouts, payments, renewals, provider adapters, entitlements |
| internal/mneme | entitlements to drive and assistant, billing first in the deletion hook |
| drive | quota = plan storage (entitlements), per-user override still wins, default if billing is down |
| assistant | prices every model call and keeps the daily AI budget from the plan, `MNEME_USAGE_DAILY_MICROS` if billing is down |
| infra | schema, migrate line, gateway routes (webhooks public, the rest signed in) |
| web | «підписка» page, fake checkout page, account menu link |
