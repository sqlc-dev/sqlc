-- name: CastConstant :one
SELECT 1::w.x.y.z;

-- name: CastParam :one
SELECT $1::w.x.y.z;
