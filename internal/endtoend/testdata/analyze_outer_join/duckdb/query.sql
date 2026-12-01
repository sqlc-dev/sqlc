-- name: InnerJoin :many
SELECT p.id, s.status
FROM players p
JOIN statuses s ON s.player_id = p.id;

-- name: LeftJoin :many
SELECT p.id, p.name, s.status
FROM players p
LEFT JOIN statuses s ON s.player_id = p.id;

-- name: RightJoin :many
SELECT p.name, s.status
FROM players p
RIGHT JOIN statuses s ON s.player_id = p.id;

-- name: FullJoin :many
SELECT p.name, s.status
FROM players p
FULL JOIN statuses s ON s.player_id = p.id;

-- name: LeftJoinStar :many
SELECT *
FROM players p
LEFT JOIN statuses s ON s.player_id = p.id;
