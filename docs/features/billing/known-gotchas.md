# Known gotchas

- Billing down: drive uses `MNEME_FILES_DEFAULT_QUOTA_BYTES` and assistant `MNEME_USAGE_DAILY_MICROS`,
  so paying users temporarily get free limits instead of errors. Logged as `plan ... unavailable`.
- The AI budget is model cost, not requests: one chat message spends about $0.0005 on the Jev gate
  alone (≈12k input tokens), so the free $0.01 lasts about twenty small-talk messages and fewer
  deck actions. Tune `MNEME_SUBSCRIPTIONS_*_AI_DAILY_MICROS` with real `ai usage charged` logs.
- A renewal charge that succeeds after a checkout replaced the subscription is logged
  (`renewal succeeded for a subscription that moved on`) and must be refunded by hand.
- Account deletion deletes payment rows; real providers keep their own receipts, but tax rules may
  require keeping ours. Decide before production.
- Test renewals with `MNEME_BILLING_MONTH_LENGTH=5m` in `infra/.env` or «завершити період зараз».
