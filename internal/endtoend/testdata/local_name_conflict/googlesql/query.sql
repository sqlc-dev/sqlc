-- name: Email :many
SELECT CAST(@`email!` AS STRING) AS id;

-- name: OneErrColumn :one
SELECT CAST(@id AS INT64) AS `err!`;
