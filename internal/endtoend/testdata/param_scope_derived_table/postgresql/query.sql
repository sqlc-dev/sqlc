-- name: FilterDerivedTable :many
SELECT n.id FROM (SELECT id, name FROM node) AS n WHERE n.name = $1;

-- name: FilterDerivedTableBetween :many
SELECT n.id FROM (SELECT id, name FROM node) AS n
JOIN node_address a ON a.node_id = n.id
WHERE n.name BETWEEN $1 AND $2;

-- name: FilterInsideDerivedTable :many
SELECT n.id FROM (SELECT id FROM node WHERE name = $1) AS n
JOIN node_address a ON a.node_id = n.id;

-- name: FilterNestedDerivedTable :many
SELECT o.id FROM (SELECT n.id, n.title FROM (SELECT id, name AS title FROM node) AS n) AS o
WHERE o.title = $1;
