-- name: ReadTable :many
SELECT id, items FROM db_record;

-- name: ReadDuck :many
SELECT id, dbs FROM duck_record;

-- name: ReadAny :many
SELECT id, ys FROM an_record;
