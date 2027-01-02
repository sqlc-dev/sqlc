-- Only the first and last queries can be formatted without losing something.

-- name: First :many
select id from a where (id = 1) and (id <> 2);

-- name: JoinAlias :many
select x.id from (a join b using (id)) as x;

-- name: UsingAlias :many
select x.id from a join b using (id) as x;

-- name: BitString :one
select bit_count(b'101');

-- name: ParameterDefault :exec
create function f(p text default 'baz') returns text as $$ select p $$ language sql;

-- name: QuotedBody :exec
create function g(p text) returns text as $$ select p || ', ' || p; $$ language sql;

-- name: Last :many
select   id from a;
