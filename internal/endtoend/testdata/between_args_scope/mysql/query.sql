-- name: ListAuthorsWithCTE :many
-- https://github.com/sqlc-dev/sqlc/issues/2983
WITH page AS (SELECT id FROM authors WHERE authors.created_at BETWEEN ? AND ?)
SELECT * FROM authors
INNER JOIN page ON page.id = authors.id
ORDER BY name;

-- name: JoinedTable :many
-- https://github.com/sqlc-dev/sqlc/issues/4135
SELECT authors.id FROM authors
JOIN books ON books.author_id = authors.id
WHERE authors.created_at BETWEEN ? AND ?;

-- name: JoinedAlias :many
SELECT a.id FROM authors a
JOIN books b ON b.author_id = a.id
WHERE b.created_at BETWEEN ? AND ?;

-- name: UnqualifiedInsideCTE :many
WITH page AS (SELECT id FROM authors WHERE created_at BETWEEN ? AND ?)
SELECT books.id FROM books JOIN page ON page.id = books.author_id;
