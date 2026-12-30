-- name: SelectTrueFalse :one
SELECT TRUE AS yes, false AS no;

-- name: CaseTrueFalse :many
SELECT CASE WHEN id > 10 THEN TRUE ELSE FALSE END AS big FROM users;

-- name: CoalesceTrue :many
SELECT coalesce(active, TRUE) AS active FROM users;

-- name: ListActive :many
SELECT id FROM users WHERE active = TRUE ORDER BY TRUE;
