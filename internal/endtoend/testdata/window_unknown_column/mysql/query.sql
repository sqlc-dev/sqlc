-- name: UnknownOrderBy :many
SELECT row_number() OVER (ORDER BY whatever.id) AS n FROM worker;

-- name: UnknownPartitionBy :many
SELECT count(*) OVER (PARTITION BY nope) AS n FROM worker;

-- name: UnknownArgument :many
SELECT lag(nope) OVER (ORDER BY id) AS n FROM worker;

-- name: UnknownNamedWindow :many
SELECT rank() OVER w AS n FROM worker WINDOW w AS (ORDER BY nope);
