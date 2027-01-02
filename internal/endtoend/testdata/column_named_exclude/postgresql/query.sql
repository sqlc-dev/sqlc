-- name: ListRules :many
SELECT id, exclude FROM rules;

-- name: ListFilters :many
SELECT * FROM filters;

-- name: ListRooms :many
SELECT room FROM bookings;
