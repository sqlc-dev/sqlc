-- name: ListStar :many
SELECT * FROM unnest(@vals::text[]) WITH ORDINALITY AS t (value, n);

-- name: ListDefaultNames :many
SELECT * FROM unnest(@vals::text[]) WITH ORDINALITY;

-- name: ListTableAlias :many
SELECT v, v.ordinality FROM unnest(@vals::text[]) WITH ORDINALITY AS v;

-- name: ListJoined :many
SELECT a.id, t.value, t.n
FROM array_values AS a, unnest(a.vals) WITH ORDINALITY AS t (value, n)
WHERE t.n > @after
ORDER BY t.n;

-- name: ListRowsFrom :many
SELECT * FROM ROWS FROM (unnest(@vals::text[]), generate_series(1, @last::int)) WITH ORDINALITY AS r (value, i, n);
