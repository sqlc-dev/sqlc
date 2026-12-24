-- name: FilterCTEColumn :many
WITH p AS (SELECT id, price FROM products)
SELECT p.id FROM p WHERE p.price > ?;

-- name: FilterCTEBetween :many
WITH p AS (SELECT id, price FROM products)
SELECT p.id FROM p WHERE p.price BETWEEN ? AND ?;

-- name: FilterInsideCTE :many
WITH p AS (SELECT id, price FROM products WHERE price > ?)
SELECT p.id, p.price FROM p;

-- name: FilterOneOfTwoCTEs :many
WITH p AS (SELECT id, price FROM products),
     q AS (SELECT product_id, price FROM discounts)
SELECT p.id FROM p JOIN q ON q.product_id = p.id WHERE q.price = ?;
