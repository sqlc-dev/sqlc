-- Only the first and last queries can be formatted without losing something.

-- name: First :many
select a from t where (a = 1) and (b = 2);

-- name: Parentheses :many
select (a - (b - 1)) * 2 from t;

-- name: ParenthesesInOrderBy :many
select a from t order by (a + 1) * 2 desc;

-- name: RenamedFunctions :one
select insert('abc', 1, 2, 'x'), char(65);

-- name: UnprintableCall :one
select db1.adddate('2004-04-31');

-- name: Last :many
select   a from t;
