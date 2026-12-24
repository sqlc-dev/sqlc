-- name: JoinedUnqualified :many
SELECT authors.id FROM authors
JOIN books ON books.author_id = authors.id
WHERE created_at BETWEEN ? AND ?;
