-- name: UpsertVisitor :exec
INSERT INTO visitors (id, user_id, first_seen_at, last_seen_at, ip, country, user_agent, bot, views)
VALUES (@id, sqlc.narg('user_id'), @at, @at, @ip, @country, @user_agent, @bot, 1)
ON CONFLICT (id) DO UPDATE SET
    user_id      = COALESCE(EXCLUDED.user_id, visitors.user_id),
    last_seen_at = GREATEST(visitors.last_seen_at, EXCLUDED.last_seen_at),
    ip           = EXCLUDED.ip,
    country      = EXCLUDED.country,
    user_agent   = EXCLUDED.user_agent,
    bot          = visitors.bot OR EXCLUDED.bot,
    views        = visitors.views + 1;

-- name: InsertView :exec
INSERT INTO page_views (id, visitor_id, user_id, at, path, referrer, ip, country, user_agent, bot)
VALUES (@id, @visitor_id, sqlc.narg('user_id'), @at, @path, @referrer, @ip, @country, @user_agent, @bot);

-- name: GetVisitor :one
SELECT id, user_id, first_seen_at, last_seen_at, ip, country, user_agent, bot, views
FROM visitors WHERE id = @id;

-- name: ListVisitors :many
SELECT id, user_id, first_seen_at, last_seen_at, ip, country, user_agent, bot, views
FROM visitors
WHERE (@kind::text = ''
       OR (@kind = 'guests' AND user_id IS NULL AND NOT bot)
       OR (@kind = 'users' AND user_id IS NOT NULL)
       OR (@kind = 'bots' AND bot))
  AND (@ip::text = '' OR ip LIKE @ip || '%')
  AND (sqlc.narg('before')::timestamptz IS NULL OR (last_seen_at, id) < (sqlc.narg('before')::timestamptz, @before_id::uuid))
ORDER BY last_seen_at DESC, id DESC
LIMIT @row_limit;

-- name: ListUserVisitors :many
SELECT id, user_id, first_seen_at, last_seen_at, ip, country, user_agent, bot, views
FROM visitors WHERE user_id = @user_id
ORDER BY last_seen_at DESC, id DESC
LIMIT @row_limit;

-- name: ListViews :many
SELECT id, visitor_id, user_id, at, path, referrer, ip, country, user_agent, bot
FROM page_views
WHERE visitor_id = ANY(@visitor_ids::uuid[])
  AND (sqlc.narg('before')::timestamptz IS NULL OR at < sqlc.narg('before')::timestamptz)
ORDER BY at DESC, id DESC
LIMIT @row_limit;

-- name: SummaryTotals :one
SELECT count(DISTINCT v.visitor_id)::int AS visitors,
       count(DISTINCT v.visitor_id) FILTER (WHERE vi.user_id IS NULL AND NOT vi.bot)::int AS guests,
       count(DISTINCT v.visitor_id) FILTER (WHERE vi.user_id IS NOT NULL)::int AS users,
       count(*) FILTER (WHERE NOT v.bot)::int AS views,
       count(DISTINCT v.visitor_id) FILTER (WHERE vi.bot)::int AS bots
FROM page_views v JOIN visitors vi ON vi.id = v.visitor_id
WHERE v.at >= @since;

-- name: SummaryDays :many
SELECT (date_trunc('day', at AT TIME ZONE @zone::text))::date AS day,
       count(DISTINCT visitor_id)::int AS visitors,
       count(*)::int AS views
FROM page_views
WHERE at >= @since AND NOT bot
GROUP BY 1
ORDER BY 1;

-- name: TopPaths :many
SELECT path AS key, count(*)::int AS n
FROM page_views WHERE at >= @since AND NOT bot
GROUP BY path ORDER BY n DESC, path LIMIT @row_limit;

-- name: TopReferrers :many
SELECT referrer AS key, count(*)::int AS n
FROM page_views WHERE at >= @since AND NOT bot AND referrer <> ''
GROUP BY referrer ORDER BY n DESC, referrer LIMIT @row_limit;

-- name: TopCountries :many
SELECT country AS key, count(DISTINCT visitor_id)::int AS n
FROM page_views WHERE at >= @since AND NOT bot AND country <> ''
GROUP BY country ORDER BY n DESC, country LIMIT @row_limit;

-- name: DeleteUserVisitors :execrows
DELETE FROM visitors WHERE user_id = @user_id;

-- name: DeleteViewsBefore :execrows
DELETE FROM page_views WHERE at < @before;

-- name: DeleteVisitorsBefore :execrows
DELETE FROM visitors WHERE last_seen_at < @before;

-- name: DeleteUserViews :execrows
DELETE FROM page_views WHERE user_id = @user_id;
