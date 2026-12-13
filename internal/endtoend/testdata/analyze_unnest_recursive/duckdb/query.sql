-- name: ListItems :many
SELECT id, unnest(items, recursive := true) FROM transactions;

-- name: ListItemsCTE :many
WITH i AS (SELECT id, unnest(items, recursive := true) FROM transactions)
SELECT id, type, amount FROM i WHERE amount > $1;

-- name: ListNestedRecursive :many
SELECT id, unnest(nested, recursive := true) FROM transactions;

-- name: ListNestedMaxDepth :many
SELECT id, unnest(nested, max_depth := 2) FROM transactions;

-- name: ListStructWithList :many
SELECT id, unnest(list_in_struct, recursive := true) FROM transactions;

-- name: UnnestStruct :many
SELECT id, unnest(point) FROM transactions;

-- name: UnnestListMaxDepthOne :many
SELECT id, unnest(items, max_depth := 1) AS item FROM transactions;
