-- name: ListTransactions :many
SELECT id, items FROM transactions;

-- name: GetTransactionItems :one
SELECT items FROM transactions WHERE id = $1;

-- name: ListTransactionsLabeled :many
SELECT id, items AS entries, 'ok'::VARCHAR AS status FROM transactions;

-- name: InsertTransaction :exec
INSERT INTO transactions (id, items) VALUES ($1, $2);

-- name: ListEvents :many
SELECT id, entries, fixed_items, batches FROM events;

-- name: ListAdhocItems :many
SELECT [{'type': 'refund', 'amount': 10, 'occurred_at': TIMESTAMP '2026-01-01 00:00:00'}]::STRUCT(type VARCHAR, amount INTEGER, occurred_at TIMESTAMP)[] AS entries;

-- name: MapEntries :one
SELECT map_entries(MAP {'a': 1, 'b': 2}) AS entries;

-- name: GetFoo :many
SELECT id, "rows", 1::INTEGER AS extra FROM get_foo;
