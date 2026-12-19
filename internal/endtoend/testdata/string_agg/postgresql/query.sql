-- name: JustNames :one
SELECT string_agg(name, ', ' ORDER BY name)
FROM authors;

-- name: Nicks :one
SELECT string_agg(nick, ',') AS nicks FROM authors;

-- name: Codes :one
SELECT string_agg(code, ',') AS codes FROM authors;

-- name: IDs :one
SELECT string_agg(id::text, ',') AS ids FROM authors;

-- name: NamesWithSeparator :one
SELECT string_agg(name, $1) AS names FROM authors;

-- name: Avatars :one
SELECT string_agg(avatar, '\x00'::bytea) AS avatars FROM authors;
