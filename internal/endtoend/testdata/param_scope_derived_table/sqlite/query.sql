-- name: PingNodeAddress :exec
-- https://github.com/sqlc-dev/sqlc/issues/3132
UPDATE node_address
SET pinged_at = unixepoch('subsec')
FROM (SELECT id, name FROM node) AS n
WHERE node_address.node_id = n.id AND node_address.hostport = ? AND n.name = ?;

-- name: FilterDerivedTable :many
SELECT n.id FROM (SELECT id, name FROM node) AS n WHERE n.name = ?;
