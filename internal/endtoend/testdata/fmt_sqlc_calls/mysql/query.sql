-- name: Arg :many
select id from users where name = sqlc.arg(name);

-- name: Narg :many
select id from users where name = coalesce(sqlc.narg('name'), name);

-- name: Slice :many
select id from users where id in (sqlc.slice(ids));

-- name: Embed :many
select sqlc.embed(users) from users;

-- name: KeepSpelling :many
select id from users where name = sqlc.arg(userName) or name = sqlc.arg("otherName");

-- name: KeepComment :many
select id, sqlc.embed(users) from users
where sqlc.arg(first) = name -- sqlc.arg(comment)
and name <> 'sqlc.arg(string)'and id > sqlc.arg(min_id)and id < 10;

-- name: SplitCall :many
select id from users where name = sqlc . narg (
  'name'
) and id > 1;

-- name: Plain :many
select id from users;

-- name: Unterminated :many
select id from users where id > sqlc.arg(min_id)
