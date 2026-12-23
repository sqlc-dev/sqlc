-- name: GetBetweenPrices :many
SELECT  *
FROM    products
WHERE   price BETWEEN ? AND ?;

-- name: GetBetweenPricesTable :many
SELECT  *
FROM    products
WHERE   products.price BETWEEN ? AND ?;

-- name: GetBetweenPricesTableAlias :many
SELECT  *
FROM    products as p
WHERE   p.price BETWEEN ? AND ?;

-- name: GetBetweenPricesNamed :many
SELECT  *
FROM    products
WHERE   price BETWEEN sqlc.arg(min_price) AND sqlc.arg(max_price);

-- name: GetBetweenJoinedProductPrices :many
SELECT  products.*
FROM    discounts
JOIN    products ON products.id = discounts.product_id
WHERE   products.price BETWEEN ? AND ?;

-- name: GetBetweenJoinedDiscountPrices :many
SELECT  p.*
FROM    products AS p
JOIN    discounts AS d ON p.id = d.product_id
WHERE   d.price BETWEEN ? AND ?;
