-- name: ListFilters :many
SELECT * FROM filters;

-- name: ListByOperator :many
SELECT id FROM filters WHERE operator = $1 ORDER BY operator;

-- name: CreateFilter :one
INSERT INTO filters (id, operator, value) VALUES ($1, $2, $3) RETURNING *;
