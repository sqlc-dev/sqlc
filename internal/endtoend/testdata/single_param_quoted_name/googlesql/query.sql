-- name: Hyphen :many
SELECT CAST(@`a-b` AS INT64) AS id;

-- name: Dollar :many
SELECT CAST(@`a$b` AS INT64) AS id;

-- name: Space :many
SELECT CAST(@`My Param` AS INT64) AS id;

-- name: Keyword :many
SELECT CAST(@`type!` AS INT64) AS id;

-- name: SameColumnAndParam :one
SELECT CAST(@`x!` AS INT64) AS `x!`;
