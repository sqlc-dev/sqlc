-- name: CountEvents :one
SELECT count() FROM events;

-- name: CountWithParam :one
SELECT count() FROM events WHERE value = {count:UInt64};

-- name: SumValues :one
SELECT sum(value) FROM events;

-- name: NextValues :many
SELECT value + 1 FROM events;

-- name: Days :many
SELECT toDate(day) FROM events;

-- name: NumberLiteral :one
SELECT 1;

-- name: SymbolLiteral :one
SELECT '*';
