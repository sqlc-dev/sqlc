-- name: InsertSelect :exec
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, ? FROM games WHERE team_id = ?;

-- name: InsertSelectAlias :exec
INSERT INTO players (id, game_id, captain_id, nickname)
SELECT games.*, ?, ? AS nick FROM games;

-- name: InsertSelectUnion :exec
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, ? FROM games WHERE team_id = 1
UNION ALL
SELECT id, id, ? FROM games WHERE team_id = 2;

-- name: InsertSelectWithCTE :exec
WITH team_games AS (SELECT id FROM games WHERE team_id = ?)
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, ? FROM team_games;

-- name: InsertValuesWithCTE :exec
WITH team_games AS (SELECT id FROM games WHERE team_id = ?)
INSERT INTO players (id, game_id, captain_id)
VALUES (?, (SELECT id FROM team_games), ?);

-- name: UpsertPlayer :one
INSERT INTO players (id, game_id, captain_id) VALUES (?, ?, ?)
ON CONFLICT (id) DO UPDATE SET game_id = ?, captain_id = EXCLUDED.captain_id + ?
WHERE players.game_id < ? AND nickname = ?
RETURNING *;
