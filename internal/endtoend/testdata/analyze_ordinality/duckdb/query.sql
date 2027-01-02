-- name: DefaultName :many
SELECT ordinality FROM generate_series(1, 3) WITH ORDINALITY;

-- name: Renamed :many
SELECT e.id, t.n FROM events AS e, generate_series(1, 3) WITH ORDINALITY AS t (x, n);
