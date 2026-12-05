-- name: LatestConversation :one
SELECT * FROM concierge_conversations
WHERE user_id = $1 AND updated_at >= $2
ORDER BY updated_at DESC
LIMIT 1;

-- name: GetConversation :one
SELECT * FROM concierge_conversations WHERE id = $1 AND user_id = $2;

-- name: InsertConversation :exec
INSERT INTO concierge_conversations (id, user_id, awaiting, pending_text, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateConversation :execrows
UPDATE concierge_conversations SET awaiting = $3, pending_text = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: InsertMessage :exec
INSERT INTO concierge_messages (id, conversation_id, user_id, role, text, created_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: RecentMessages :many
SELECT * FROM (
    SELECT * FROM concierge_messages WHERE conversation_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2
) recent ORDER BY created_at, id;

-- name: CountUserMessagesSince :one
SELECT count(*) FROM concierge_messages WHERE user_id = $1 AND role = 'user' AND created_at >= $2;

-- name: InsertClassification :exec
INSERT INTO concierge_classifications (message_id, user_id, classifier, model, scores, tone, about_mneme, has_target, route, clarify, uncertain, reason, latency_ms, created_at, signals)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);

-- name: InsertReport :exec
INSERT INTO concierge_reports (id, user_id, conversation_id, kind, status, title, summary, context, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListReports :many
SELECT * FROM concierge_reports
WHERE (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
ORDER BY created_at DESC
LIMIT sqlc.arg(row_limit);

-- name: UpdateReportStatus :execrows
UPDATE concierge_reports SET status = $2, updated_at = $3 WHERE id = $1;

-- name: InsertPendingAction :exec
INSERT INTO concierge_pending_actions (id, user_id, conversation_id, kind, deck_id, deck_name, card_ids, questions, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: LivePendingAction :one
SELECT * FROM concierge_pending_actions
WHERE conversation_id = $1 AND user_id = $2 AND expires_at > $3
ORDER BY created_at DESC
LIMIT 1;

-- name: OpenReports :many
SELECT * FROM concierge_reports
WHERE kind = $1 AND status IN ('new', 'seen') AND created_at >= $2
ORDER BY created_at DESC
LIMIT sqlc.arg(row_limit);

-- name: TakePendingAction :one
DELETE FROM concierge_pending_actions WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: DeleteUserReports :execrows
DELETE FROM concierge_reports WHERE user_id = $1;

-- name: DeleteUserClassifications :execrows
DELETE FROM concierge_classifications WHERE user_id = $1;

-- name: DeleteUserConversations :execrows
DELETE FROM concierge_conversations WHERE user_id = $1;

-- name: DeleteConversationsBefore :execrows
DELETE FROM concierge_conversations WHERE updated_at < $1;
