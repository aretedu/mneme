-- name: EnsureQuota :exec
INSERT INTO quotas (owner_id, used_bytes, file_count, updated_at)
VALUES ($1, 0, 0, $2)
ON CONFLICT (owner_id) DO NOTHING;

-- name: ReserveSpace :execrows
UPDATE quotas
SET used_bytes = used_bytes + sqlc.arg(size)::bigint,
    file_count = file_count + 1,
    updated_at = sqlc.arg(updated_at)
WHERE owner_id = sqlc.arg(owner_id)
  AND used_bytes + sqlc.arg(size)::bigint <= COALESCE(quota_bytes, sqlc.arg(plan_quota)::bigint);

-- name: ReleaseSpace :exec
UPDATE quotas
SET used_bytes = GREATEST(used_bytes - sqlc.arg(size)::bigint, 0),
    file_count = GREATEST(file_count - sqlc.arg(files)::bigint, 0),
    updated_at = sqlc.arg(updated_at)
WHERE owner_id = sqlc.arg(owner_id);

-- name: GetUsage :one
SELECT used_bytes, file_count, COALESCE(quota_bytes, sqlc.arg(plan_quota)::bigint)::bigint AS quota_bytes
FROM quotas
WHERE owner_id = sqlc.arg(owner_id);

-- name: InsertFile :exec
INSERT INTO files (id, owner_id, service, name, content_type, size_bytes, object_key, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetFile :one
SELECT id, owner_id, service, name, content_type, size_bytes, object_key, created_at
FROM files
WHERE owner_id = $1 AND id = $2;

-- name: ListFilesRecent :many
SELECT id, owner_id, service, name, content_type, size_bytes, object_key, created_at
FROM files
WHERE owner_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: ListFilesBySize :many
SELECT id, owner_id, service, name, content_type, size_bytes, object_key, created_at
FROM files
WHERE owner_id = $1
ORDER BY size_bytes DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: DeleteFiles :many
DELETE FROM files
WHERE owner_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[])
RETURNING id, owner_id, service, name, content_type, size_bytes, object_key, created_at;

-- name: DeleteOwnerFiles :many
DELETE FROM files
WHERE owner_id = $1
RETURNING id, owner_id, service, name, content_type, size_bytes, object_key, created_at;

-- name: DeleteQuota :exec
DELETE FROM quotas
WHERE owner_id = $1;

-- name: GetQuotaOverride :one
SELECT quota_bytes
FROM quotas
WHERE owner_id = $1;

-- name: SetQuotaOverride :exec
INSERT INTO quotas (owner_id, used_bytes, file_count, quota_bytes, updated_at)
VALUES (sqlc.arg(owner_id), 0, 0, sqlc.narg(quota_bytes), sqlc.arg(updated_at))
ON CONFLICT (owner_id) DO UPDATE
SET quota_bytes = EXCLUDED.quota_bytes, updated_at = EXCLUDED.updated_at;
