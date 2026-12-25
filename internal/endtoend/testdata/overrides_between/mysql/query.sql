-- name: ListProductsBetweenCodes :many
SELECT * FROM products WHERE code BETWEEN ? AND ?;

-- name: ListProductsBetweenNamedCodes :many
SELECT * FROM products WHERE code BETWEEN sqlc.arg(min_code) AND sqlc.arg(max_code);

-- name: ListProductsByCode :many
SELECT * FROM products WHERE code = ?;
