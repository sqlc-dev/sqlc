-- name: FilterCTE :many
WITH p AS (SELECT id, price AS cost FROM products)
SELECT p.id FROM p WHERE p.cost > ?;

-- name: FilterCTEUnqualified :many
WITH p AS (SELECT id, price FROM products)
SELECT p.id FROM p WHERE price > ?;

-- name: FilterDerivedTable :many
SELECT n.id FROM (SELECT id, price AS cost FROM products) AS n WHERE n.cost BETWEEN ? AND ?;
