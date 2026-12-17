-- name: GetConversation :one
SELECT * FROM concierge_conversations WHERE id = $1 AND user_id = $2;

-- name: InsertConversation :exec
INSERT INTO concierge_conversations (id, user_id, title, awaiting, pending_text, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: EmptyConversation :one
SELECT c.* FROM concierge_conversations c
WHERE c.user_id = $1 AND NOT EXISTS (SELECT 1 FROM concierge_messages m WHERE m.conversation_id = c.id)
ORDER BY c.updated_at DESC
LIMIT 1;

-- name: CountConversations :one
SELECT COUNT(*) FROM concierge_conversations WHERE user_id = $1;

-- name: RenameConversation :execrows
UPDATE concierge_conversations SET title = $3 WHERE id = $1 AND user_id = $2;

-- name: TitleConversation :exec
UPDATE concierge_conversations SET title = $3 WHERE id = $1 AND user_id = $2 AND title = '';

-- name: DeleteConversation :execrows
DELETE FROM concierge_conversations WHERE id = $1 AND user_id = $2;

-- name: UpdateConversation :execrows
UPDATE concierge_conversations SET awaiting = $3, pending_text = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: InsertMessage :exec
INSERT INTO concierge_messages (id, conversation_id, user_id, role, text, created_at, actions)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: RecentMessages :many
SELECT * FROM (
    SELECT * FROM concierge_messages WHERE conversation_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2
) recent ORDER BY created_at, id;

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

-- name: ListUserConversations :many
SELECT c.id, c.title, c.created_at, c.updated_at, COUNT(m.id)::bigint AS messages
FROM concierge_conversations c
LEFT JOIN concierge_messages m ON m.conversation_id = c.id
WHERE c.user_id = $1
GROUP BY c.id
ORDER BY c.updated_at DESC
LIMIT sqlc.arg(row_limit);

-- name: ListUserMessages :many
SELECT m.id, m.conversation_id, m.role, m.text, m.created_at, COALESCE(cl.route, '')::text AS route
FROM concierge_messages m
LEFT JOIN concierge_classifications cl ON cl.message_id = m.id
WHERE m.user_id = $1
  AND (sqlc.narg(conversation_id)::uuid IS NULL OR m.conversation_id = sqlc.narg(conversation_id)::uuid)
  AND m.created_at < sqlc.arg(before)
ORDER BY m.created_at DESC, m.id DESC
LIMIT sqlc.arg(row_limit);

-- name: ListUserReports :many
SELECT * FROM concierge_reports
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT sqlc.arg(row_limit);
