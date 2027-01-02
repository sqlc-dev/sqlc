-- name: LimitOffset :many
SELECT id FROM games ORDER BY id LIMIT sqlc.arg('limit')::int OFFSET sqlc.arg('offset')::int;

-- name: LimitOffsetSign :many
SELECT id FROM games WHERE team_id = @team_id ORDER BY id LIMIT @page_size::int OFFSET @page_start::int;

-- name: SelectWithCTE :many
WITH team_games AS (
  SELECT id FROM games WHERE team_id = sqlc.arg('team_id')
)
SELECT players.id FROM players
JOIN team_games ON team_games.id = players.game_id
WHERE captain_id = sqlc.arg('captain_id');

-- name: SourceOrder :many
SELECT id FROM players WHERE game_id = @game_id AND captain_id = @captain_id;

-- name: DeleteWithCTE :exec
WITH team_games AS (
  SELECT id FROM games WHERE team_id = sqlc.arg('team_id')
)
DELETE FROM players USING team_games
WHERE game_id = team_games.id AND captain_id = sqlc.arg('captain_id');

-- name: UpdateFrom :exec
UPDATE players SET game_id = @game_id
FROM (SELECT id FROM games WHERE team_id = @team_id) g
WHERE g.id = players.game_id AND captain_id = @captain_id;

-- name: InsertWithCTE :exec
WITH team_games AS (
  SELECT id FROM games WHERE team_id = @team_id
)
INSERT INTO players (id, game_id, captain_id)
SELECT id, id, @captain_id FROM team_games;

-- name: RepeatedName :many
SELECT id FROM games WHERE id > @floor ORDER BY id LIMIT @page_size::int OFFSET @floor::int;

-- name: NumberedAndNamed :many
SELECT id FROM games WHERE id > $1 ORDER BY id LIMIT @page_size::int OFFSET @page_start::int;

-- name: Numbered :many
SELECT id FROM games ORDER BY id LIMIT $1::int OFFSET $2::int;
