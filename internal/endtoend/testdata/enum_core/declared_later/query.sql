-- name: ByRole :many
SELECT * FROM accounts WHERE role = $1;
