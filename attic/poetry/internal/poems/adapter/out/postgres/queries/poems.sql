-- name: InsertPoem :exec
INSERT INTO poems (id, user_id, folder_id, title, author, authorship, language, source, body, voice, first_line, stanzas, lines, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16);

-- name: GetPoem :one
SELECT id, user_id, folder_id, title, author, authorship, language, source, body, voice, first_line, stanzas, lines, version, created_at, updated_at
FROM poems
WHERE id = $1 AND user_id = $2;

-- name: ListPoems :many
SELECT id, user_id, folder_id, title, author, authorship, language, source, voice, first_line, stanzas, lines, version, created_at, updated_at
FROM poems
WHERE user_id = $1
ORDER BY created_at, id;

-- name: CountPoems :one
SELECT count(*) FROM poems WHERE user_id = $1;

-- name: UpdatePoem :execrows
UPDATE poems
SET title = $4, author = $5, authorship = $6, language = $7, source = $8, body = $9, voice = $10,
    first_line = $11, stanzas = $12, lines = $13, version = version + 1, updated_at = $14
WHERE id = $1 AND user_id = $2 AND version = $3;

-- name: MovePoem :execrows
UPDATE poems
SET folder_id = $3, updated_at = $4
WHERE id = $1 AND user_id = $2;

-- name: DeletePoem :execrows
DELETE FROM poems WHERE id = $1 AND user_id = $2;

-- name: DeleteUserPoems :execrows
DELETE FROM poems WHERE user_id = $1;

-- name: ListFolders :many
SELECT id, user_id, parent_id, name, created_at, updated_at
FROM folders
WHERE user_id = $1
ORDER BY name, id;

-- name: InsertFolder :exec
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateFolder :execrows
UPDATE folders
SET parent_id = $3, name = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: DeleteFolder :execrows
DELETE FROM folders WHERE id = $1 AND user_id = $2;

-- name: DeleteUserFolders :execrows
DELETE FROM folders WHERE user_id = $1;
