-- name: GetBetweenPrices :many
SELECT products.id
FROM products JOIN discounts ON products.id = discounts.product_id
WHERE price BETWEEN ? AND ?;
