-- name: TotalFloat :one
SELECT SUM(length) FROM foo;

-- name: TotalInt :one
SELECT SUM(count) FROM foo;

-- name: TotalBig :one
SELECT SUM(big) FROM foo;

-- name: TotalNumeric :one
SELECT SUM(price) FROM foo;
