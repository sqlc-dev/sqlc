-- name: ListItems :many
SELECT t.id, u.it FROM transactions t, unnest(t.items) AS u(it);

-- name: ListNums :many
SELECT u.n FROM transactions t, unnest(t.nums) AS u(n);

-- name: UnnestBare :many
SELECT unnest FROM transactions t, unnest(t.nums);

-- name: UnnestAlias :many
SELECT n FROM transactions t, unnest(t.nums) AS n;

-- name: UnnestSelect :many
SELECT unnest(nums) AS n FROM transactions;

-- name: UnnestBoth :many
SELECT unnest(nums) AS n, unnest(flags) AS f FROM transactions;

-- name: UnnestFiltered :many
SELECT unnest(nums) AS n FROM transactions WHERE id = $1;
