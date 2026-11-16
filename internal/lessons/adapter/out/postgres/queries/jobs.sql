-- name: InsertJob :exec
INSERT INTO jobs (id, owner_id, kind, deck_id, title, config, status, progress, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 0, $8, $8);

-- name: CountActiveJobs :one
SELECT count(*) FROM jobs WHERE owner_id = $1 AND status IN ('queued', 'running');

-- name: GetJob :one
SELECT id, owner_id, kind, deck_id, title, config, status, progress, file_id, clips, duration_ms, error, created_at, updated_at, started_at, finished_at
FROM jobs
WHERE owner_id = $1 AND id = $2;

-- name: ListJobs :many
SELECT id, owner_id, kind, deck_id, title, config, status, progress, file_id, clips, duration_ms, error, created_at, updated_at, started_at, finished_at
FROM jobs
WHERE owner_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ClaimJob :one
UPDATE jobs
SET status = 'running', started_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz, progress = 0
WHERE id = (
    SELECT j.id FROM jobs j
    WHERE j.status = 'queued'
    ORDER BY j.created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING id, owner_id, kind, deck_id, title, config, status, progress, file_id, clips, duration_ms, error, created_at, updated_at, started_at, finished_at;

-- name: RequeueRunning :execrows
UPDATE jobs SET status = 'queued', progress = 0, started_at = NULL, updated_at = $1
WHERE status = 'running';

-- name: SetProgress :exec
UPDATE jobs SET progress = $2, clips = $3, updated_at = $4
WHERE id = $1 AND status = 'running';

-- name: FinishJob :execrows
UPDATE jobs
SET status = sqlc.arg(status)::text, progress = sqlc.arg(progress)::integer, file_id = sqlc.narg(file_id)::uuid,
    clips = sqlc.arg(clips)::integer, duration_ms = sqlc.arg(duration_ms)::bigint, error = sqlc.arg(error)::text,
    title = sqlc.arg(title)::text, updated_at = sqlc.arg(now), finished_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND status IN ('queued', 'running');

-- name: CancelJob :execrows
UPDATE jobs SET status = 'canceled', updated_at = $3, finished_at = $3
WHERE owner_id = $1 AND id = $2 AND status IN ('queued', 'running');

-- name: DeleteJob :execrows
DELETE FROM jobs WHERE owner_id = $1 AND id = $2 AND status NOT IN ('queued', 'running');

-- name: ReleaseJobFiles :execrows
UPDATE jobs SET file_id = NULL, updated_at = sqlc.arg(now)
WHERE owner_id = sqlc.arg(owner_id) AND file_id = ANY(sqlc.arg(file_ids)::uuid[]);

-- name: DeleteOwnerJobs :execrows
DELETE FROM jobs WHERE owner_id = $1;
