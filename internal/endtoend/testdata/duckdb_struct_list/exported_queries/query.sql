-- name: GetFooEvent :many
SELECT id, events FROM get_foo;

-- name: GetAdhoc :many
SELECT [{'b': 'ok'}]::STRUCT(b VARCHAR)[] AS events;

-- name: GetAdhocEvent :one
SELECT 1::INTEGER AS v;
