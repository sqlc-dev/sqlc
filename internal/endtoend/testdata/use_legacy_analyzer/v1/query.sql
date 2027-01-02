-- name: GetNickname :one
SELECT NULLIF(name, $2::text) AS nickname FROM players WHERE id = $1;
