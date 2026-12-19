-- name: TitlesByAuthor :many
SELECT author_id, array_agg(title) AS titles
FROM books
GROUP BY author_id;

-- name: SortedTitlesByAuthor :many
SELECT author_id, array_agg(title ORDER BY title) AS titles
FROM books
GROUP BY author_id;

-- name: PagesByAuthor :many
SELECT author_id, array_agg(pages) AS pages
FROM books
GROUP BY author_id;
