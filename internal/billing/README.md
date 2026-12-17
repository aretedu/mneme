# billing group

Subscriptions and payments. Plans give more library space (drive) and a larger daily AI budget
for the assistant chat. The group owns the subscription state machine and the renewal
scheduler; a payment provider only runs checkouts, charges a saved method and sends webhooks.
There is no real provider yet. `none` (the default, and production) sells nothing; `fake` (local
stack) is a simulated checkout with test cards, no money moves.

Feature: `kb/features/billing.md`. Module: `subscriptions`. A group of the mneme monolith
(`internal/billing`); the app is built and run from the repo root ([README](../../README.md)).

## Plans

| plan | storage | AI budget / day | month | year |
|---|---|---|---|---|
| free | 128 MiB | $0.25 | — | — |
| plus | 2 GiB | $1 | $1 | $10 |
| pro | 10 GiB | $3 | $5 | $50 |

Prices are integer minor units (cents). The AI budget is in micro-dollars (`10000` = $0.01) of
model cost: assistant prices every model call by its tokens and shows people only the percent of
the day's budget they used, never dollars. Since 2026-12-17 the chat runs on Sonnet and a month
at the daily maximum costs more than the plan ($30 of AI for plus at $1, $90 for pro at $5); the
plan prices must be revisited before real payments (ADR-0035 in the kb). Every number is
configurable (see config); the catalog must keep paid plans strictly more expensive per period
and never give less than a lower plan.

## Rules

- No subscription row = free. `active` and `past_due` give the paid plan, `ended` gives free.
- Upgrade (higher plan with the same or longer period, or month → year) is paid now: price of the
  new plan minus the unused share of the current period. The new period starts at payment.
- Downgrade or shorter period is scheduled for the end of the period (`next`); free = cancel.
- Cancel keeps the plan until the period end; `resume` undoes it. Cancel while past due ends now.
- Renewal: at `period_end` the worker creates a pending payment, charges the saved method with the
  payment id as idempotency key, then settles it. Failure → `past_due`, retries after
  `RETRY_DELAYS` (1d, 3d, 5d), then `ended`. A checkout of any paid plan while past due recovers it.
- Provider `none`: checkouts answer 409, the fake routes do not exist, webhooks are refused and
  `/billing` shows the plans as not on sale. Plans already bought last until the period end and then
  end, because a saved method is charged only by the provider that saved it. Grants from the admin
  console still work.
- Webhooks are verified by the provider adapter and are idempotent (paid checkout, settled payment).

## HTTP

Signed in (gateway sets `X-User-ID`):

| route | body → response |
|---|---|
| `GET /api/billing/plans` | `{"currency","provider","plans":[{"id","limits","prices"}]}` |
| `GET /api/billing/subscription` | `{"plan","limits","subscription":{…}\|null,"method","lastPayment":{"plan","period","amount","currency","paidAt"}\|null}` |
| `POST /api/billing/quote` | `{"plan","period"}` → `{"price","credit","amount","currency"}`; 409 same plan or schedule-only |
| `POST /api/billing/checkouts` | `{"plan","period"}` → 201 checkout with `url` to open; 409 while sales are closed |
| `GET /api/billing/checkouts/{id}` | checkout with `status` `open\|paid\|failed\|expired` |
| `POST /api/billing/subscription/cancel` / `resume` | overview; 409 without a subscription |
| `POST /api/billing/subscription/schedule` | `{"plan","period"}` → overview; 409 for upgrades |
| `GET /api/billing/payments?limit=20` | `{"payments":[…]}` |

Public (no auth, the provider signs the body): `POST /api/billing/webhooks/{provider}`.

Fake provider only: `GET`/`POST /api/billing/fake/checkouts/{id}` (`{"card"}`) for the test checkout
page, `POST /api/billing/fake/end-period` to renew now.

Test cards: `4242424242424242` pays and renews, `4000000000000341` pays but every renewal is
declined, `4000000000009995` and `4000000000000002` are declined.

## In-process API

- `Entitlements(ctx, user)` — plan and limits; drive and assistant read it through
  `internal/mneme/bridges.go` and fall back to their own defaults when it fails.
- `DeleteUserData` — first step of the account deletion hook; also erases the group's audit events.
- For the admin console (`internal/mneme/adminbilling.go`): billing account (plan, subscription,
  50 payments and checkouts), plans for up to 500 ids, grant a plan (plus or pro until a future
  date, no charge, does not renew), cancel, end the subscription now.
- Audit: user actions are recorded in `billing.audit_events` (shared migrations from `kit/audit`,
  applied by `infra/postgres/migrate.sh`) and erased with the account.

## Adding a real provider

Implement `usecase.Provider` (`CreateCheckout`, `Charge`, `ParseWebhook`, `ForgetMethod`) in
`internal/billing/subscriptions/adapter/out/<provider>`, select it in `subscriptions.New` by
`MNEME_SUBSCRIPTIONS_PROVIDER`, route its webhook to `/api/billing/webhooks/<provider>`.
Nothing else changes.

## Config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers, audit) are in the
root [README](../../README.md). The group reads:

| env | default |
|---|---|
| `MNEME_SUBSCRIPTIONS_PROVIDER` | `none`; `fake` for local work |
| `MNEME_SUBSCRIPTIONS_FAKE_SECRET` | required for fake, ≥16 chars (webhook HMAC) |
| `MNEME_SUBSCRIPTIONS_RETURN_URL` | `http://localhost/billing` |
| `MNEME_SUBSCRIPTIONS_CURRENCY` | `USD` |
| `MNEME_SUBSCRIPTIONS_{FREE,PLUS,PRO}_{STORAGE_BYTES,AI_DAILY_MICROS}` | table above |
| `MNEME_SUBSCRIPTIONS_{PLUS,PRO}_PRICE_{MONTH,YEAR}` | table above, cents |
| `MNEME_SUBSCRIPTIONS_MONTH_LENGTH` | `0s` = calendar month; e.g. `5m` for testing renewals (year = 12×) |
| `MNEME_SUBSCRIPTIONS_RETRY_DELAYS` | `24h,72h,120h` |
| `MNEME_SUBSCRIPTIONS_CHECKOUT_TTL` / `_PENDING_AFTER` | `30m` / `1h` |
| `MNEME_SUBSCRIPTIONS_RENEWAL_BATCH` / `_RENEWAL_INTERVAL` | `50` / `1m` |

## Tasks

Run, test, lint and generate from the repo root. A new migration:
`task migrate:create DIR=internal/billing/subscriptions -- <name>`.
