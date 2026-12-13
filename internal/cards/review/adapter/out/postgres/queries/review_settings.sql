-- name: GetReviewSettings :one
SELECT user_id, deck_id, algorithm, retire_after, retention, updated_at
FROM review_settings
WHERE user_id = $1 AND deck_id = $2;

-- name: UpsertReviewSettings :exec
INSERT INTO review_settings (user_id, deck_id, algorithm, retire_after, retention, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, deck_id) DO UPDATE
SET algorithm = EXCLUDED.algorithm,
    retire_after = EXCLUDED.retire_after,
    retention = EXCLUDED.retention,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteReviewSettings :exec
DELETE FROM review_settings
WHERE user_id = $1 AND deck_id = $2;
