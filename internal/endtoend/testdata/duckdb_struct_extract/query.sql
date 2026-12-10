-- name: ListAmounts :many
WITH entries AS (
    SELECT id, unnest(items) AS item
    FROM transactions
)
SELECT id, struct_extract(item, 'amount') AS amount
FROM entries;

-- name: ListLabels :many
SELECT id, struct_extract(info, 'LABEL') AS label,
    struct_extract(struct_extract(info, 'details'), 'active') AS active,
    struct_extract(info, 'É') AS upper_value,
    struct_extract(info, 'é') AS lower_value,
    struct_extract(info, 'full, "name"') AS full_name
FROM items;
