-- name: AddUsage :exec
WITH total AS (
    INSERT INTO ai_totals (day, spent_micros)
    VALUES (@day, @micros)
    ON CONFLICT (day) DO UPDATE SET spent_micros = ai_totals.spent_micros + EXCLUDED.spent_micros
)
INSERT INTO ai_usage (user_id, day, spent_micros)
VALUES (@user_id, @day, @micros)
ON CONFLICT (user_id, day) DO UPDATE SET spent_micros = ai_usage.spent_micros + EXCLUDED.spent_micros;

-- name: SpentOn :one
SELECT COALESCE(SUM(spent_micros), 0)::bigint AS spent
FROM ai_usage
WHERE user_id = @user_id AND day = @day;

-- name: TotalOn :one
SELECT COALESCE(SUM(spent_micros), 0)::bigint AS spent
FROM ai_totals
WHERE day = @day;

-- name: DeleteTotalsBefore :execrows
DELETE FROM ai_totals WHERE day < @day;

-- name: DeleteUserUsage :execrows
DELETE FROM ai_usage WHERE user_id = @user_id;

-- name: DeleteUsageBefore :execrows
DELETE FROM ai_usage WHERE day < @day;

-- name: InsertCall :exec
INSERT INTO ai_calls (id, user_id, at, model, feature, input_tokens, output_tokens, micros)
VALUES (@id, @user_id, @at, @model, @feature, @input_tokens, @output_tokens, @micros);

-- name: ListCalls :many
SELECT * FROM ai_calls
WHERE user_id = @user_id AND at < @before
ORDER BY at DESC, id DESC
LIMIT @row_limit;

-- name: ListDays :many
SELECT day, spent_micros FROM ai_usage
WHERE user_id = @user_id AND day >= @since
ORDER BY day DESC;

-- name: TokenTotals :one
SELECT COALESCE(SUM(input_tokens), 0)::bigint AS input_tokens,
       COALESCE(SUM(output_tokens), 0)::bigint AS output_tokens
FROM ai_calls
WHERE user_id = @user_id AND at >= @since;

-- name: DeleteUsageDay :execrows
DELETE FROM ai_usage WHERE user_id = @user_id AND day = @day;

-- name: DeleteUserCalls :execrows
DELETE FROM ai_calls WHERE user_id = @user_id;

-- name: DeleteCallsBefore :execrows
DELETE FROM ai_calls WHERE at < @at;
