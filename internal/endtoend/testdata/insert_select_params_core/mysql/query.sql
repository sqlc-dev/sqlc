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
INSERT INTO players (id, game_id, captain_id)
WITH team_games AS (SELECT id FROM games WHERE team_id = ?)
SELECT id, id, ? FROM team_games;

-- name: UpsertPlayer :exec
INSERT INTO players (id, game_id, captain_id) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE game_id = ?, nickname = ?;

-- name: UpsertPlayerRowAlias :exec
INSERT INTO players (id, game_id, captain_id) VALUES (?, ?, ?) AS new
ON DUPLICATE KEY UPDATE game_id = new.game_id, nickname = ?;

-- name: UpsertPlayerColumnAliases :exec
INSERT INTO players (id, game_id) VALUES (?, ?) AS new(p, g)
ON DUPLICATE KEY UPDATE game_id = g, captain_id = new.p + ?;

-- name: UpsertSelect :exec
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, ? FROM games
ON DUPLICATE KEY UPDATE game_id = games.team_id, nickname = ?;
