-- name: LimitOffset :many
SELECT id FROM games ORDER BY id LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: LimitOffsetSign :many
SELECT id FROM games WHERE team_id = @team_id ORDER BY id LIMIT @page_size OFFSET @page_start;

-- name: SelectWithCTE :many
WITH team_games AS (
  SELECT id FROM games WHERE team_id = sqlc.arg('team_id')
)
SELECT players.id FROM players
JOIN team_games ON team_games.id = players.game_id
WHERE captain_id = sqlc.arg('captain_id');

-- name: SourceOrder :many
SELECT id FROM players WHERE game_id = @game_id AND captain_id = @captain_id;
