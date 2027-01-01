-- name: AliasHidesTable :many
SELECT t.name FROM public.items t WHERE public.items.id = $1;

-- name: AliasHidesStar :many
SELECT public.items.* FROM public.items t;

-- name: AliasHidesCountStar :one
SELECT count(public.items.*) FROM public.items t;
