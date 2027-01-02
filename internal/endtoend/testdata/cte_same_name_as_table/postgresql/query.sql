-- name: FilterQualifiedTable :many
-- https://github.com/sqlc-dev/sqlc/issues/4827
WITH items AS (SELECT 'x'::text AS id)
SELECT public.items.id FROM public.items WHERE public.items.id = $1;

-- name: FilterQualifiedTableBareColumn :many
WITH items AS (SELECT 'x'::text AS id)
SELECT id FROM public.items WHERE id = $1;

-- name: FilterQualifiedTableAlias :many
WITH items AS (SELECT 'x'::text AS id)
SELECT t.id FROM public.items t WHERE t.id = $1;

-- name: StarQualifiedTable :many
WITH items AS (SELECT 'x'::text AS id)
SELECT * FROM public.items;

-- name: FilterCTE :many
WITH items AS (SELECT 'x'::text AS id)
SELECT items.id FROM items WHERE items.id = $1;

-- name: JoinCTEAndQualifiedTable :many
WITH items AS (SELECT 'x'::text AS id)
SELECT c.id AS cte_id, t.id AS table_id
FROM items c JOIN public.items t ON t.id::text = c.id
WHERE c.id = $1 AND t.id = $2;
