-- name: GetUser :one
SELECT id, display_name, display_label FROM users WHERE id = ?;

-- name: GetPost :one
SELECT id, headline, content, created_at FROM posts WHERE id = ?;

-- name: ListPoints :many
SELECT id, y, caption FROM points;
