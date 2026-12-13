-- name: InsertAssociation :exec
INSERT INTO associations (id, user_id, poem_id, line_start, line_end, anchor, detached, drawing, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetAssociation :one
SELECT id, user_id, poem_id, line_start, line_end, anchor, detached, drawing, created_at, updated_at
FROM associations
WHERE id = $1 AND user_id = $2;

-- name: ListAssociations :many
SELECT id, user_id, poem_id, line_start, line_end, anchor, detached, drawing, created_at, updated_at
FROM associations
WHERE user_id = $1 AND poem_id = $2
ORDER BY line_start, created_at, id;

-- name: CountAssociations :one
SELECT count(*) FROM associations WHERE user_id = $1 AND poem_id = $2;

-- name: UpdateAssociation :execrows
UPDATE associations
SET line_start = $3, line_end = $4, anchor = $5, detached = $6, drawing = $7, updated_at = $8
WHERE id = $1 AND user_id = $2;

-- name: DeleteAssociation :execrows
DELETE FROM associations WHERE id = $1 AND user_id = $2;

-- name: DeletePoemAssociations :execrows
DELETE FROM associations WHERE user_id = $1 AND poem_id = $2;

-- name: DeleteUserAssociations :execrows
DELETE FROM associations WHERE user_id = $1;
