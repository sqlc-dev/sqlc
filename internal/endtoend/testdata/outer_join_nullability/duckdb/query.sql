-- name: ListPlayers :many
SELECT p.id, p.name, i.status
FROM players p LEFT JOIN injuries i ON i.player_id = p.id;

-- name: ListInjuries :many
SELECT players.name, injuries.status
FROM players RIGHT JOIN injuries ON injuries.player_id = players.id;

-- name: ListPlayersAndInjuries :many
SELECT p.name, i.status
FROM players p FULL JOIN injuries i ON i.player_id = p.id;

-- name: ListNested :many
SELECT p.name AS player, t.name AS teammate, i.status
FROM players p
LEFT JOIN (players t INNER JOIN injuries i ON i.player_id = t.id)
    ON t.id = p.id;

-- name: ListInjuryDetails :many
SELECT p.name, i.*
FROM players p LEFT JOIN injuries i ON i.player_id = p.id;

-- name: ListMatchedInjuries :many
SELECT p.name, i.status
FROM players p INNER JOIN injuries i ON i.player_id = p.id;
