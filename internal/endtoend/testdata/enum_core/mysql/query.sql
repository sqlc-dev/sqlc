/* name: CreateUser :exec */
INSERT INTO users (id, size, alt, perms) VALUES (?, ?, ?, ?);

/* name: ViewBySize :many */
SELECT id, user_size FROM user_sizes WHERE user_size = ?;

/* name: ViewOfView :many */
SELECT user_size FROM sizes;

/* name: FromCTE :many */
WITH c AS (SELECT size AS s, alt FROM users) SELECT c.s, c.alt FROM c;

/* name: InSizes :many */
SELECT id FROM users WHERE size IN (sqlc.slice('sizes'));

/* name: Expressions :many */
SELECT MIN(size) AS smallest, COALESCE(alt, 'none') AS alt_or_none FROM users GROUP BY alt;
