-- name: DBParam :exec
DELETE FROM t WHERE db = $1;

-- name: OneErrParamAndColumn :one
SELECT err FROM t WHERE err = $1;

-- name: BatchExecParam :batchexec
DELETE FROM t WHERE batch = $1;

-- name: BatchBrParam :batchexec
DELETE FROM t WHERE br = $1;

-- name: BatchManyItems :batchmany
SELECT items FROM t WHERE id = $1;

-- name: BatchManyRows :batchmany
SELECT "rows" FROM t WHERE id = $1;

-- name: BatchOneB :batchone
SELECT b FROM t WHERE id = $1;

-- name: BatchOneF :batchone
SELECT f FROM t WHERE id = $1;

-- name: BatchOneT :batchone
SELECT "t" FROM t WHERE id = $1;

-- name: BatchOneErr :batchone
SELECT err FROM t WHERE id = $1;

-- name: BatchOneRow :batchone
SELECT "row" FROM t WHERE id = $1;
