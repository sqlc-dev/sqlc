-- name: Name :many
SELECT id FROM t WHERE name IN (sqlc.slice('name'));

-- name: SliceQuery :many
SELECT id FROM t WHERE `query` IN (sqlc.slice('query'));

-- name: CopyE :copyfrom
INSERT INTO t (e) VALUES (?);

-- name: CopyResult :copyfrom
INSERT INTO t (result) VALUES (?);
