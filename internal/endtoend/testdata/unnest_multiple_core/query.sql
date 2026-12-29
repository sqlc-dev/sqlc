-- name: CreateMemories :exec
INSERT INTO memories (memory, score)
SELECT * FROM unnest(@memories::text[], @scores::int[]);

-- name: CreateMemoriesNamed :many
INSERT INTO memories (memory, score)
SELECT u.memory, u.score
FROM unnest(@memories::text[], @scores::int[]) AS u (memory, score)
RETURNING *;

-- name: ListPairs :many
SELECT * FROM unnest(@memories::text[], @scores::int[]) AS u (memory, score);

-- name: ListUnnamedPairs :many
SELECT * FROM unnest(@memories::text[], @scores::int[]);

-- name: FindMemories :many
SELECT m.id, u.score AS wanted
FROM memories m
JOIN unnest(@memories::text[], @scores::int[]) AS u (memory, score) ON u.memory = m.memory;

-- name: ListNames :many
SELECT u.name FROM unnest(@names::text[]) AS u (name);

-- name: ListRowsFrom :many
SELECT * FROM ROWS FROM (unnest(@memories::text[]), generate_series(1, @last::int)) AS r (memory, n);
