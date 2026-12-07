-- name: ListTransactions :many
SELECT id, items FROM transactions ORDER BY id;

-- name: GetTransactionItems :one
SELECT items FROM transactions WHERE id = $1;

-- name: InsertTransaction :exec
INSERT INTO transactions (id, items) VALUES ($1, $2);

-- name: ListEvents :many
SELECT id, entries FROM events ORDER BY id;

-- name: ListAdhocItems :many
SELECT [{'type': 'refund', 'amount': 10}]::STRUCT(type VARCHAR, amount INTEGER)[] AS entries;

-- name: MapEntries :one
SELECT map_entries(MAP {'a': 1, 'b': 2}) AS entries;
