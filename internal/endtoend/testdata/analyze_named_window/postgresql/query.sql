-- name: NamedWindow :many
SELECT row_number() OVER w FROM worker WINDOW w AS (ORDER BY url = $1, id);
