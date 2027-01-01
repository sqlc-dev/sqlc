-- https://github.com/sqlc-dev/sqlc/issues/4300

-- name: Argument :many
SELECT id, ARRAY_AGG(whatever.*) FROM worker GROUP BY id;

-- name: ArgumentColumn :one
SELECT ARRAY_AGG(whatever.id) FROM worker;

-- name: ArgumentHiddenByAlias :one
SELECT COUNT(worker.*) FROM worker w;

-- name: OrderBy :one
SELECT ARRAY_AGG(id ORDER BY whatever.id) FROM worker;

-- name: Filter :one
SELECT COUNT(*) FILTER (WHERE whatever.id IS NULL) FROM worker;

-- name: PartitionBy :many
SELECT COUNT(*) OVER (PARTITION BY whatever.id) FROM worker;

-- name: WindowOrderBy :many
SELECT row_number() OVER (ORDER BY nope) FROM worker;

-- name: Star :many
SELECT whatever.* FROM worker;
