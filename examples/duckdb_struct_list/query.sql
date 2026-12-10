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

-- name: ListTransactionsWithReceipts :many
SELECT
  t.id,
  CASE WHEN r.id IS NOT NULL THEN r.label END AS label,
  CASE WHEN r.id IS NOT NULL THEN r.amount END AS amount,
  r.lines
FROM transactions t
LEFT JOIN receipts r ON r.tx_id = t.id
ORDER BY t.id;

-- name: ListReceiptsDirect :many
SELECT label, amount, lines FROM receipts ORDER BY id;
