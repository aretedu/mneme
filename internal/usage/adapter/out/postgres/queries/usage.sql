-- name: AddUsage :exec
INSERT INTO ai_usage (user_id, day, spent_micros)
VALUES (@user_id, @day, @micros)
ON CONFLICT (user_id, day) DO UPDATE SET spent_micros = ai_usage.spent_micros + EXCLUDED.spent_micros;

-- name: SpentOn :one
SELECT COALESCE(SUM(spent_micros), 0)::bigint AS spent
FROM ai_usage
WHERE user_id = @user_id AND day = @day;

-- name: DeleteUserUsage :execrows
DELETE FROM ai_usage WHERE user_id = @user_id;

-- name: DeleteUsageBefore :execrows
DELETE FROM ai_usage WHERE day < @day;
