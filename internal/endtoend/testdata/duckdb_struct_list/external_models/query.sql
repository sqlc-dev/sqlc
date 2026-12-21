-- name: GetTransactionItems :one
SELECT items FROM transactions WHERE id = $1;

-- name: GetAdhocEvents :many
SELECT [{'user_id': 1, 'first_name': 'Ada', 'occurred_at': TIMESTAMP '2026-01-01 00:00:00'}]::STRUCT(user_id INTEGER, first_name VARCHAR, occurred_at TIMESTAMP)[] AS events;

-- name: GetFoo :many
SELECT [{'wanted': 1}]::STRUCT(wanted INTEGER)[] AS events;
