-- name: GetPerson :one
SELECT * FROM people WHERE id = $1;

-- name: ListFeelings :many
SELECT * FROM feelings;

-- name: ListByFeeling :many
SELECT id, size FROM people WHERE feeling = $1 AND size = $2;

-- name: ListByFeelings :many
SELECT id FROM people WHERE feeling = ANY($1) ORDER BY id;

-- name: CastFeeling :one
SELECT $1::mood AS feeling, $2::hr.level AS level;

-- name: CreatePerson :exec
INSERT INTO people (id, feeling, previous, history, level, size)
VALUES ($1, $2, $3, [$2, 'ok'], $4, $5);

-- name: Extremes :one
SELECT max(feeling) AS feeling, max(size) AS size FROM people;

-- name: Labels :one
SELECT enum_range(NULL::mood) AS labels, history[1] AS first FROM people WHERE id = $1;

-- name: SetHistory :exec
UPDATE people SET history = $1, flags = $2 WHERE id = $3;

-- name: ListByHistory :many
SELECT id FROM people WHERE history = $1::mood[];
