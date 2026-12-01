# Known gotchas

- Billing down: drive uses `MNEME_FILES_DEFAULT_QUOTA_BYTES` and assistant its own daily limits,
  so paying users temporarily get free limits instead of errors. Logged as `plan ... unavailable`.
- The editor counts requests in memory per assistant instance; the plan only changes the limit.
- A renewal charge that succeeds after a checkout replaced the subscription is logged
  (`renewal succeeded for a subscription that moved on`) and must be refunded by hand.
- Account deletion deletes payment rows; real providers keep their own receipts, but tax rules may
  require keeping ours. Decide before production.
- Test renewals with `MNEME_BILLING_MONTH_LENGTH=5m` in `infra/.env` or «завершити період зараз».
