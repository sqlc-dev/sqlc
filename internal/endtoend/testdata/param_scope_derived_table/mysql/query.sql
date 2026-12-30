-- name: FilterDerivedTable :many
SELECT n.id FROM (SELECT id, name FROM node) AS n WHERE n.name = ?;

-- name: FilterDerivedTableBetween :many
SELECT n.id FROM (SELECT id, name FROM node) AS n
JOIN node_address a ON a.node_id = n.id
WHERE n.name BETWEEN ? AND ?;

-- name: FilterInsideDerivedTable :many
SELECT n.id FROM (SELECT id FROM node WHERE name = ?) AS n
JOIN node_address a ON a.node_id = n.id;
