ALTER TABLE concierge_conversations ADD COLUMN title text NOT NULL DEFAULT '';

UPDATE concierge_conversations c
SET title = m.title
FROM (
    SELECT DISTINCT ON (conversation_id)
        conversation_id, btrim(left(regexp_replace(btrim(text), '\s+', ' ', 'g'), 48)) AS title
    FROM concierge_messages
    WHERE role = 'user'
    ORDER BY conversation_id, created_at, id
) m
WHERE m.conversation_id = c.id;
