-- name: RowNumber :many
SELECT id, row_number() OVER (ORDER BY id) AS n FROM worker;

-- name: Unaliased :many
SELECT row_number() OVER (ORDER BY id) FROM worker;

-- name: CountByBucket :many
SELECT id, count(id) OVER (PARTITION BY n + ?) AS total FROM worker;

-- name: CountAll :many
SELECT id, count(*) OVER () AS total FROM worker;

-- name: Previous :many
SELECT id, lag(url, ?) OVER (ORDER BY id) AS url FROM worker;

-- name: NamedWindow :many
SELECT id, rank() OVER w AS position FROM worker WHERE url <> ? WINDOW w AS (PARTITION BY n + ? ORDER BY id DESC);

-- name: RowsFrame :many
SELECT id, max(url) OVER (ORDER BY id ROWS BETWEEN ? PRECEDING AND ? FOLLOWING) AS url FROM worker;

-- name: IntervalFrame :many
SELECT id, count(*) OVER (ORDER BY started_at RANGE INTERVAL ? DAY PRECEDING) AS total FROM worker;
