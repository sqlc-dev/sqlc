SELECT id FROM users WHERE name = @name AND bio = ?;
SELECT id FROM users WHERE name = :name OR bio = :name OR id = ?;
SELECT id FROM users WHERE id IN (sqlc.slice(ids)) AND name = sqlc.arg(name) AND bio = ?;
