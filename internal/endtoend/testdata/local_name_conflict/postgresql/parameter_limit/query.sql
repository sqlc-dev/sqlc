-- name: Email :many
SELECT id FROM t WHERE email = $1 AND name = $2;

-- name: Err :one
SELECT err FROM t WHERE err = $1 AND ctx = $2;
