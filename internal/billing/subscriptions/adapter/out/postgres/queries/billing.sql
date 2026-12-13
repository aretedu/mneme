-- name: GetSubscription :one
SELECT * FROM subscriptions WHERE user_id = $1;

-- name: LockSubscription :one
SELECT * FROM subscriptions WHERE user_id = $1 FOR UPDATE;

-- name: UpsertSubscription :exec
INSERT INTO subscriptions (user_id, plan, period, status, period_start, period_end, cancel_at_period_end,
                           next_plan, next_period, retries, next_attempt_at, renewing_payment_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
ON CONFLICT (user_id) DO UPDATE
SET plan = EXCLUDED.plan,
    period = EXCLUDED.period,
    status = EXCLUDED.status,
    period_start = EXCLUDED.period_start,
    period_end = EXCLUDED.period_end,
    cancel_at_period_end = EXCLUDED.cancel_at_period_end,
    next_plan = EXCLUDED.next_plan,
    next_period = EXCLUDED.next_period,
    retries = EXCLUDED.retries,
    next_attempt_at = EXCLUDED.next_attempt_at,
    renewing_payment_id = EXCLUDED.renewing_payment_id,
    updated_at = EXCLUDED.updated_at;

-- name: ClaimDueSubscriptions :many
SELECT * FROM subscriptions
WHERE status IN ('active', 'past_due')
  AND renewing_payment_id IS NULL
  AND next_attempt_at <= sqlc.arg(now)
ORDER BY next_attempt_at
LIMIT sqlc.arg(max_rows)
FOR UPDATE SKIP LOCKED;

-- name: GetMethod :one
SELECT * FROM payment_methods WHERE user_id = $1;

-- name: UpsertMethod :exec
INSERT INTO payment_methods (user_id, provider, token, label, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE
SET provider = EXCLUDED.provider, token = EXCLUDED.token, label = EXCLUDED.label, created_at = EXCLUDED.created_at;

-- name: InsertCheckout :exec
INSERT INTO checkouts (id, user_id, plan, period, price, credit, amount, currency, status, provider,
                       provider_ref, url, failure, created_at, expires_at, completed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16);

-- name: GetCheckout :one
SELECT * FROM checkouts WHERE user_id = $1 AND id = $2;

-- name: LockCheckout :one
SELECT * FROM checkouts WHERE id = $1 FOR UPDATE;

-- name: UpdateCheckout :exec
UPDATE checkouts
SET status = $2, provider_ref = $3, failure = $4, completed_at = $5
WHERE id = $1;

-- name: InsertPayment :exec
INSERT INTO payments (id, user_id, kind, plan, period, amount, currency, status, provider, provider_ref,
                      failure, checkout_id, created_at, settled_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: LockPayment :one
SELECT * FROM payments WHERE id = $1 FOR UPDATE;

-- name: UpdatePayment :exec
UPDATE payments
SET status = $2, provider_ref = $3, failure = $4, settled_at = $5
WHERE id = $1;

-- name: ListPayments :many
SELECT * FROM payments
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: LastPaidPayment :one
SELECT * FROM payments
WHERE user_id = $1 AND status = 'succeeded'
ORDER BY settled_at DESC NULLS LAST, created_at DESC, id DESC
LIMIT 1;

-- name: StalePayments :many
SELECT * FROM payments
WHERE status = 'pending' AND kind = 'renewal' AND created_at < sqlc.arg(before)
ORDER BY created_at
LIMIT sqlc.arg(max_rows);

-- name: DeleteUserPayments :execrows
DELETE FROM payments WHERE user_id = $1;

-- name: DeleteUserCheckouts :execrows
DELETE FROM checkouts WHERE user_id = $1;

-- name: DeleteUserMethod :execrows
DELETE FROM payment_methods WHERE user_id = $1;

-- name: DeleteUserSubscription :execrows
DELETE FROM subscriptions WHERE user_id = $1;

-- name: ListCheckouts :many
SELECT * FROM checkouts
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ListSubscriptionsByUsers :many
SELECT * FROM subscriptions
WHERE user_id = ANY(sqlc.arg(user_ids)::uuid[]);
