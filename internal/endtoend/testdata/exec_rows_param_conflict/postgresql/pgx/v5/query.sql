-- https://github.com/sqlc-dev/sqlc/issues/4115

-- name: UpdateResult :execrows
UPDATE example_table SET state = $1, result = $2 WHERE id = $3;
