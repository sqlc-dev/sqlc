-- name: ListIDs :many
SELECT b.id, b.a_id FROM s.a JOIN s.b ON a.id = b.a_id;
