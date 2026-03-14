-- name: UpsertConversation :one
INSERT INTO conversations (platform_id, external_id, title, created_at, updated_at, message_count, model_slug)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (platform_id, external_id) DO UPDATE SET
    title = EXCLUDED.title,
    updated_at = EXCLUDED.updated_at,
    message_count = EXCLUDED.message_count,
    model_slug = EXCLUDED.model_slug
RETURNING id;

-- name: ListConversations :many
SELECT c.id, c.external_id, c.title, c.created_at, c.updated_at,
       c.message_count, c.model_slug,
       p.name AS platform_name, p.display_name AS platform_display_name
FROM conversations c
JOIN platforms p ON c.platform_id = p.id
ORDER BY c.updated_at DESC
LIMIT $1 OFFSET $2;

-- name: CountConversations :one
SELECT COUNT(*) FROM conversations;

-- name: GetConversation :one
SELECT c.id, c.external_id, c.title, c.created_at, c.updated_at,
       c.message_count, c.model_slug,
       p.name AS platform_name, p.display_name AS platform_display_name
FROM conversations c
JOIN platforms p ON c.platform_id = p.id
WHERE c.id = $1;

-- name: SearchConversations :many
SELECT c.id, c.external_id, c.title, c.created_at, c.updated_at,
       c.message_count, c.model_slug,
       p.name AS platform_name, p.display_name AS platform_display_name
FROM conversations c
JOIN platforms p ON c.platform_id = p.id
WHERE c.title ILIKE '%' || @query::text || '%'
ORDER BY c.updated_at DESC
LIMIT $1 OFFSET $2;

-- name: CountSearchConversations :one
SELECT COUNT(*)
FROM conversations
WHERE title ILIKE '%' || @query::text || '%';

-- name: UpdateConversationMessageCount :exec
UPDATE conversations
SET message_count = (SELECT COUNT(*) FROM messages WHERE conversation_id = $1)
WHERE id = $1;
