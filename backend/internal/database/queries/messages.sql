-- name: UpsertMessage :exec
INSERT INTO messages (conversation_id, external_id, role, content, model_slug, created_at, sort_order, token_estimate)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (conversation_id, external_id) DO UPDATE SET
    content = EXCLUDED.content,
    model_slug = EXCLUDED.model_slug;

-- name: GetMessagesByConversation :many
SELECT id, external_id, role, content, model_slug, created_at, sort_order, token_estimate
FROM messages
WHERE conversation_id = $1
ORDER BY sort_order ASC;

-- name: SearchMessages :many
SELECT m.id, m.conversation_id, m.role, m.content, m.created_at,
       c.title AS conversation_title
FROM messages m
JOIN conversations c ON m.conversation_id = c.id
WHERE m.content ILIKE '%' || @query::text || '%'
ORDER BY m.created_at DESC
LIMIT $1 OFFSET $2;
