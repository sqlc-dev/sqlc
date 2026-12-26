-- name: GroupBySchemaQualified :many
SELECT app.tbl.id, count(*)
FROM app.tbl
GROUP BY app.tbl.id;

-- name: OrderBySchemaQualified :many
SELECT app.tbl.id, app.tbl.name
FROM app.tbl
ORDER BY app.tbl.id;

-- name: WhereSchemaQualified :many
SELECT id
FROM app.tbl
WHERE app.tbl.name = $1
ORDER BY app.tbl.name;

-- name: PublicSchemaQualified :many
SELECT public.other.id
FROM public.other
GROUP BY public.other.id
ORDER BY public.other.id;
