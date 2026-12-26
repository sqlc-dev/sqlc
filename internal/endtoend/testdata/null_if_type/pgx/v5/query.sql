-- name: ListNames :many
SELECT d.id, nullif(d.name, 'unnamed') AS name FROM depots d;
