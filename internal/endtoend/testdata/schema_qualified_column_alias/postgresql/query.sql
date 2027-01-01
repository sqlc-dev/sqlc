-- name: AliasHidesTable :many
SELECT t.name FROM public.items t WHERE public.items.id = $1;
