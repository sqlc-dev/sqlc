-- Only First, DeleteOrder, UpdateOrder and Last can be formatted without
-- losing something.

-- name: First :many
select a from t where (a = 1) and (b = 2);

-- name: OrIgnore :exec
insert or ignore into t (a, b) values (?, ?);

-- name: OrIgnoreUpdate :exec
update or ignore t set b = ?;

-- name: Replace :exec
replace into t (a, b) values (?, ?);

-- name: Escape :many
select a from t where b like ? escape '!';

-- name: Parentheses :many
select a from t where (a - (b - 1)) * 2 > ?;

-- name: UnaryPlus :many
select a from t where +a = ?;

-- name: WindowFrame :many
select sum(a) over (order by b rows 2 preceding) from t;

-- name: NamedWindow :many
select sum(a) over w from t window w as (order by b);

-- name: ColumnList :many
with x(n) as (select a from t) select n from x;

-- name: DeleteOrder :exec
delete from t where a > ? order by b limit 1;

-- name: UpdateOrder :exec
update t set b = ? order by a limit 1;

-- LIMIT ? OFFSET ? would swap the two arguments.
-- name: OffsetComma :many
select a from t limit ?, ?;

-- name: IndexHint :many
select a from t not indexed where a = ?;

-- name: ReturningAlias :one
insert into t (a) values (?) returning a, (select 1) as x;

-- name: QuotedString :many
select a from t where b = "text";

-- name: Explain :many
explain query plan select a from t;

-- name: Last :many
select   a from t;
