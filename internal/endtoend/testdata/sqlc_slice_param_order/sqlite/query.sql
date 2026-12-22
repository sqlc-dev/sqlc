/* name: ArgAfterSlice :many */
SELECT name FROM foo
WHERE id IN (sqlc.slice(ids))
  AND name = sqlc.arg(slug);

/* name: ArgBothSides :many */
SELECT name FROM foo
WHERE name = sqlc.arg(before)
  AND id IN (sqlc.slice(ids))
  AND name = sqlc.arg(after);

/* name: ReusedArgWithSlice :many */
SELECT name FROM foo
WHERE name = sqlc.arg(needle)
  AND (name <> sqlc.arg(needle) OR id > 0)
  AND id IN (sqlc.slice(ids));
