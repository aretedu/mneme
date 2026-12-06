# Per-app responsibility

| repo | responsibility |
|---|---|
| billing | plans, subscriptions, checkouts, payments, renewals, provider adapters, entitlements |
| contracts | `mneme.billing.v1` EntitlementService and UserDataService |
| drive | quota = plan storage (`EntitlementService`), per-user override still wins, default if billing is down |
| assistant | prices every model call and keeps the daily AI budget from the plan, `MNEME_USAGE_DAILY_MICROS` if billing is down |
| users | billing deletion hook, first in the order |
| infra | database, migrate job, service, gateway routes (webhooks public, the rest signed in) |
| web | «підписка» page, fake checkout page, account menu link |
