-- name: StatsOverview :one
SELECT
    (SELECT COUNT(*) FROM conversations) AS total_conversations,
    (SELECT COUNT(*) FROM messages) AS total_messages,
    (SELECT COUNT(DISTINCT platform_id) FROM conversations) AS total_platforms,
    (SELECT MIN(created_at) FROM conversations) AS earliest_conversation,
    (SELECT MAX(updated_at) FROM conversations) AS latest_conversation;

-- name: StatsUsageByDay :many
SELECT DATE(created_at) AS date,
       COUNT(*) AS conversation_count,
       SUM(message_count) AS message_count
FROM conversations
WHERE created_at >= @from_date::timestamptz
  AND created_at <= @to_date::timestamptz
GROUP BY DATE(created_at)
ORDER BY date;

-- name: StatsModelDistribution :many
SELECT COALESCE(model_slug, 'unknown') AS model,
       COUNT(*) AS count
FROM conversations
WHERE model_slug IS NOT NULL
GROUP BY model_slug
ORDER BY count DESC;
