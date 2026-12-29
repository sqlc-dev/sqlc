-- name: GetUser :one
SELECT id, display_name, display_label FROM users WHERE id = ?;

-- name: GetArticle :one
SELECT id, headline, content, created_at FROM articles WHERE id = ?;

-- name: ListPoints :many
SELECT x, y FROM points;
