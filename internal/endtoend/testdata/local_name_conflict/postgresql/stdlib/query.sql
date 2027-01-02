-- name: Email :many
SELECT id FROM t WHERE email = $1;

-- name: Name :exec
DELETE FROM t WHERE name = $1;

-- name: OneCtxParam :one
SELECT id FROM t WHERE ctx = $1;

-- name: OneErrParam :one
SELECT id FROM t WHERE err = $1;

-- name: OneRowParam :one
SELECT id FROM t WHERE "row" = $1;

-- name: OneStructParam :one
SELECT id, name FROM t WHERE i = $1;

-- name: ManyErrParam :many
SELECT id FROM t WHERE err = $1;

-- name: ManyItemsParam :many
SELECT id FROM t WHERE items = $1;

-- name: ManyRowsParam :many
SELECT id FROM t WHERE "rows" = $1;

-- name: ExecErrParam :exec
DELETE FROM t WHERE err = $1;

-- name: ExecRowsResultParam :execrows
DELETE FROM t WHERE result = $1;

-- name: DBParam :exec
DELETE FROM t WHERE db = $1;

-- name: OneCtxColumn :one
SELECT ctx FROM t WHERE id = $1;

-- name: OneErrColumn :one
SELECT err FROM t WHERE id = $1;

-- name: OneRowColumn :one
SELECT "row" FROM t WHERE id = $1;

-- name: OneErrParamAndColumn :one
SELECT err FROM t WHERE err = $1;

-- name: ManyErrColumn :many
SELECT err FROM t;

-- name: ManyItemsColumn :many
SELECT items FROM t;

-- name: ManyRowsColumn :many
SELECT "rows" FROM t;

-- name: ExecResultParam :execresult
DELETE FROM t WHERE result = $1;
