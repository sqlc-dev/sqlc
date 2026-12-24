-- name: FilterCTEColumn :many
-- https://github.com/sqlc-dev/sqlc/issues/3219
WITH p AS (SELECT id, price FROM products)
SELECT * FROM p WHERE p.price > sqlc.arg('min_price');

-- name: FilterCTEAlias :many
WITH p AS (SELECT id, price FROM products)
SELECT x.id FROM p AS x WHERE x.price > $1;

-- name: FilterCTERenamedColumn :many
WITH p (product_id, cost) AS (SELECT id, price FROM products)
SELECT product_id FROM p WHERE cost > $1;

-- name: FilterCTEIn :many
WITH p AS (SELECT id, name AS title FROM products)
SELECT p.id FROM p WHERE p.title IN ($1, $2);

-- name: FilterCTEBetween :many
WITH p AS (SELECT id, price FROM products)
SELECT p.id FROM p WHERE p.price BETWEEN $1 AND $2;

-- name: FilterInsideCTE :many
WITH p AS (SELECT id, price FROM products WHERE price > $1)
SELECT p.id, p.price FROM p;

-- name: FilterInsideCTEOtherTableOutside :many
WITH p AS (SELECT id FROM products WHERE price > $1)
SELECT d.product_id FROM discounts d JOIN p ON p.id = d.product_id;

-- name: FilterOneOfTwoCTEs :many
WITH p AS (SELECT id, price FROM products),
     q AS (SELECT product_id, price FROM discounts)
SELECT p.id FROM p JOIN q ON q.product_id = p.id WHERE q.price = $1;

-- name: FilterTableJoinedToCTE :many
WITH p AS (SELECT id, price FROM products)
SELECT p.id FROM p JOIN discounts ON discounts.product_id = p.id WHERE discounts.price = $1;

-- name: FilterCTEUsedTwice :many
WITH p AS (SELECT id FROM products)
SELECT p.id FROM p WHERE p.id = $1 AND p.id IN (SELECT id FROM p);

-- name: FilterCTEsUnion :many
WITH p AS (SELECT id FROM products),
     q AS (SELECT product_id FROM discounts)
SELECT p.id FROM p WHERE p.id = sqlc.arg('id')
UNION
SELECT q.product_id FROM q WHERE q.product_id = sqlc.arg('id');

-- name: DeleteUsingCTE :exec
WITH p AS (SELECT id, price AS cost FROM products)
DELETE FROM discounts USING p WHERE discounts.product_id = p.id AND p.cost < $1;

-- name: GetReferralChain :many
-- https://github.com/sqlc-dev/sqlc/issues/3924
WITH RECURSIVE referral_chain AS (
    SELECT user_id, referrer_id, 1 AS level
    FROM user_referrals r
    WHERE r.user_id = $1
    UNION ALL
    SELECT r.user_id, r.referrer_id, rc.level + 1
    FROM user_referrals r
    JOIN referral_chain rc ON r.user_id = rc.referrer_id
    WHERE rc.level < @level
)
SELECT * FROM referral_chain;
