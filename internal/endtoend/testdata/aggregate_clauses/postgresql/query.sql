-- name: CountRows :one
SELECT COUNT(worker.*) FROM worker;

-- name: CountAliasedRows :one
SELECT COUNT(w.*) FROM worker w;

-- name: OuterRow :many
SELECT id, (SELECT to_json(w.*)) AS body FROM worker w;

-- name: RowExists :many
SELECT id FROM worker w WHERE EXISTS (SELECT w.*);

-- name: UrlsInOrder :one
SELECT string_agg(url, ',' ORDER BY worker.id DESC) FROM worker;

-- name: CountFiltered :one
SELECT COUNT(*) FILTER (WHERE url = $1) FROM worker;

-- name: CountPartition :many
SELECT COUNT(*) OVER (PARTITION BY worker.url ORDER BY id ROWS $1 PRECEDING) FROM worker;
