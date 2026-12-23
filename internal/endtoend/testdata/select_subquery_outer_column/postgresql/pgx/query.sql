-- name: ListPlates :many
SELECT d.id, t.plate, (SELECT d.name) AS name
FROM depots d
LEFT JOIN trucks t ON t.depot_id = d.id;

-- name: ListNullableOuterInSubquery :many
SELECT d.id, (SELECT t.plate) AS plate
FROM depots d
LEFT JOIN trucks t ON t.depot_id = d.id;

-- name: ListNestedAndShadowed :many
SELECT
  d.id,
  (SELECT (SELECT d.name)) AS nested_name,
  (SELECT t.name FROM depots t WHERE t.id = d.id) AS shadowed_name
FROM depots d
LEFT JOIN trucks t ON t.depot_id = d.id;

-- name: ListUnqualifiedOuter :many
SELECT d.id, (SELECT name) AS name, (SELECT plate) AS plate
FROM depots d
LEFT JOIN trucks t ON t.depot_id = d.id;
