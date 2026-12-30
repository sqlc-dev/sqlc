-- name: RenameFoos :exec
UPDATE foo
JOIN JSON_TABLE('[1, 2]', '$[*]' COLUMNS (id INT PATH '$')) AS ids ON ids.id = foo.id
SET foo.name = ?;
