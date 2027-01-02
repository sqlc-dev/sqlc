-- name: ByHyphen :many
SELECT id FROM t WHERE "A-b" = $1;

-- name: BySpace :many
SELECT id FROM t WHERE "My Col" = $1;
