-- name: SearchUsers :many
SELECT id, name FROM users
WHERE name LIKE sqlc.arg(pattern) ESCAPE '\'
  AND id > sqlc.arg(min_id);

-- name: UsersInPath :many
SELECT id FROM users
WHERE name <> 'C:\' AND name <> @other;
