-- name: ListCaseNullable :many
SELECT
    id,
    CASE WHEN id = 1 THEN label END AS label,
    CASE WHEN id = 1 THEN amount END AS amount,
    CASE WHEN id = 1 THEN items END AS items
FROM details
ORDER BY id;

-- name: ListJoinedNullableCase :many
SELECT
    p.id,
    CASE WHEN d.id IS NOT NULL THEN d.label END AS label,
    CASE WHEN d.id IS NOT NULL THEN d.amount END AS amount,
    d.items
FROM parents p
LEFT JOIN details d ON d.parent_id = p.id
ORDER BY p.id;

-- name: ListDetailsDirect :many
SELECT label, amount, items
FROM details
ORDER BY id;
