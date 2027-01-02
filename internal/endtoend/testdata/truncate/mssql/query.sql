-- name: Truncate :exec
TRUNCATE TABLE bar;

-- name: TruncateWithSchema :exec
TRUNCATE TABLE dbo.bar;

-- name: TruncatePartitions :exec
TRUNCATE TABLE dbo.bar WITH (PARTITIONS (2, 4 TO 6));
