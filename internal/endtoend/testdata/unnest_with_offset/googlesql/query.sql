-- name: StarOffset :many
SELECT * FROM UNNEST([10, 20]) AS x WITH OFFSET AS off ORDER BY x;

-- name: NamedOffset :many
SELECT x, off FROM UNNEST([10, 20]) AS x WITH OFFSET off ORDER BY off;

-- name: DefaultOffset :many
SELECT offset FROM UNNEST([10, 20]) AS x WITH OFFSET;

-- name: ElementOnly :many
SELECT x FROM UNNEST([10, 20]) AS x WITH OFFSET AS off;

-- name: OrderTags :many
SELECT * FROM orders AS o, UNNEST(o.tags) AS tag WITH OFFSET AS off;

-- name: OrderTagAt :many
SELECT o.id, tag FROM orders AS o CROSS JOIN UNNEST(o.tags) AS tag WITH OFFSET AS off
WHERE off = @position;
