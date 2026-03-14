-- name: GetPlatformByName :one
SELECT id, name, display_name, created_at
FROM platforms
WHERE name = $1;

-- name: ListPlatforms :many
SELECT id, name, display_name, created_at
FROM platforms
ORDER BY id;
