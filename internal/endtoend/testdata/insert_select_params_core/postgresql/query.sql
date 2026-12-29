-- name: InsertSelect :exec
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, $1 FROM games WHERE team_id = $2;

-- name: InsertSelectAlias :exec
INSERT INTO players (id, game_id, captain_id, nickname)
SELECT games.*, $1, $2 AS nick FROM games;

-- name: InsertSelectUnion :exec
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, $1::integer FROM games WHERE team_id = 1
UNION ALL
SELECT id, id, $2::integer FROM games WHERE team_id = 2;

-- name: InsertSelectWithCTE :exec
WITH team_games AS (SELECT id FROM games WHERE team_id = $1)
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, $2 FROM team_games;

-- name: InsertValuesWithCTE :exec
WITH team_games AS (SELECT id FROM games WHERE team_id = $1)
INSERT INTO players (id, game_id, captain_id)
VALUES ($2, (SELECT id FROM team_games), $3);

-- name: InsertWithInsertCTE :one
WITH game AS (
    INSERT INTO games (id, team_id) VALUES ($1, $2) RETURNING id
)
INSERT INTO players (id, game_id, captain_id)
SELECT $3, game.id, $4 FROM game
RETURNING *;

-- name: UpsertPlayer :one
INSERT INTO players (id, game_id, captain_id) VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE SET game_id = $4, captain_id = EXCLUDED.captain_id + $5
WHERE players.game_id < $6 AND players.nickname = $7
RETURNING *;

-- name: UpsertPlayerRow :exec
INSERT INTO players (id, game_id, captain_id) VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE SET captain_id = $4, nickname = DEFAULT;
