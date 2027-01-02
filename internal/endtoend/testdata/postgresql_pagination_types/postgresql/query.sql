-- name: ListItems :many
SELECT * FROM items LIMIT $1 OFFSET $2;

-- name: ListItemsByPriority :many
SELECT * FROM items WHERE priority = $1 LIMIT $1;
