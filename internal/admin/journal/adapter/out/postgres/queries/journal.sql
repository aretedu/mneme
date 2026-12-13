-- name: InsertAction :exec
INSERT INTO admin_actions (id, admin_id, target_user_id, target_name, action, reason, payload, outcome, error, at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: FinishAction :execrows
UPDATE admin_actions SET outcome = $2, error = $3, finished_at = $4
WHERE id = $1 AND outcome = 'pending';

-- name: ListActions :many
SELECT * FROM admin_actions
WHERE target_user_id = $1
ORDER BY at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: InsertView :exec
INSERT INTO admin_views (id, admin_id, target_user_id, section, at)
VALUES ($1, $2, $3, $4, $5);

-- name: ListViews :many
SELECT * FROM admin_views
WHERE target_user_id = $1
ORDER BY at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: DeleteViewsBefore :execrows
DELETE FROM admin_views WHERE at < $1;
