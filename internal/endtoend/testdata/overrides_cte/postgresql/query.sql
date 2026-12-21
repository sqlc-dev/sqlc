-- name: FindOrCreateUser :one
WITH inserted AS (
    INSERT INTO users (email)
    VALUES ($1)
    ON CONFLICT DO NOTHING
    RETURNING id
)
SELECT id FROM inserted
UNION ALL
SELECT id FROM users WHERE email = $1;

-- name: Renamed :one
WITH first_step AS (
    SELECT id AS user_id, email, 0::bigint AS id FROM users
), second_step (result_id, address, id) AS (
    SELECT * FROM first_step
)
SELECT s.result_id AS uid, s.address, s.id FROM second_step AS s;

-- name: ExplicitOverride :one
WITH picked AS (SELECT id FROM users)
SELECT id FROM picked;

-- name: ReadUser :one
WITH selected AS (SELECT * FROM users)
SELECT * FROM selected;

-- name: NestedAliases :one
WITH direct_pick AS (
    SELECT d.email FROM (SELECT id AS email FROM users) AS d
), star_pick AS (
    SELECT * FROM (SELECT d.* FROM (SELECT email AS id FROM users) AS d) AS s
)
SELECT a.email AS user_id, b.id AS address
FROM direct_pick AS a CROSS JOIN star_pick AS b;
