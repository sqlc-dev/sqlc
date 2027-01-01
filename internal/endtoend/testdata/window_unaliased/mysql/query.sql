-- name: Unaliased :many
SELECT row_number() OVER (ORDER BY id) FROM worker;
