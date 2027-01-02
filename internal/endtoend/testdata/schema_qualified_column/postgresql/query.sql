-- name: FilterQualified :many
SELECT public.items.id, public.items.name FROM public.items WHERE public.items.id = $1;

-- name: FilterOtherSchema :many
SELECT archive.items.id, archive.items.name FROM archive.items WHERE archive.items.id = $1;

-- name: FilterUnqualifiedFrom :many
SELECT public.items.id, name FROM items WHERE public.items.name = $1;

-- name: JoinSameNamedTables :many
SELECT public.items.id, archive.items.name AS archived_name, archive.items.archived_at
FROM public.items
JOIN archive.items ON archive.items.id = public.items.id
WHERE archive.items.archived_at > $1 AND public.items.name = $2;

-- name: StarQualified :many
SELECT archive.items.*
FROM public.items
JOIN archive.items ON archive.items.id = public.items.id;

-- name: CorrelatedSubquery :many
SELECT name FROM public.items
WHERE EXISTS (SELECT 1 FROM archive.items WHERE archive.items.id = public.items.id AND archive.items.name = $1);

-- name: UpdateQualified :exec
UPDATE archive.items SET name = $1 WHERE archive.items.id = $2;

-- name: DeleteQualified :many
DELETE FROM public.items WHERE public.items.id = $1 RETURNING public.items.name;

-- name: SameNamedCTE :many
-- https://github.com/sqlc-dev/sqlc/issues/4827
WITH items AS (SELECT 'x'::text AS id)
SELECT public.items.id FROM public.items WHERE public.items.id = $1;

-- name: CountStarQualified :one
SELECT count(archive.items.*) AS archived, max(public.items.id)::int AS max_id
FROM public.items
LEFT JOIN archive.items ON archive.items.id = public.items.id;
