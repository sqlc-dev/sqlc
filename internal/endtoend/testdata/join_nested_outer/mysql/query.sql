-- name: LeftRightJoin :many
SELECT a.name, b.title, c.title
FROM authors a
LEFT JOIN books b ON b.author_id = a.id
RIGHT JOIN books c ON c.author_id = a.id;

-- name: InnerRightJoin :many
SELECT a.name, b.title, c.title
FROM authors a
INNER JOIN books b ON b.author_id = a.id
RIGHT JOIN books c ON c.author_id = a.id;

-- name: RightRightJoin :many
SELECT a.name, b.title, c.title
FROM authors a
RIGHT JOIN books b ON b.author_id = a.id
RIGHT JOIN books c ON c.author_id = a.id;

-- name: CrossRightJoin :many
SELECT a.name, b.title, c.title
FROM authors a
CROSS JOIN books b
RIGHT JOIN books c ON c.author_id = a.id;

-- name: RightLeftJoin :many
SELECT a.name, b.title, c.title
FROM authors a
RIGHT JOIN books b ON b.author_id = a.id
LEFT JOIN books c ON c.author_id = a.id;

-- name: LeftNestedInnerJoin :many
SELECT a.name, b.title, c.title
FROM authors a
LEFT JOIN (books b INNER JOIN books c ON c.id = b.id) ON b.author_id = a.id;

-- name: LeftNestedLeftJoin :many
SELECT a.name, b.title, c.title
FROM authors a
LEFT JOIN (books b LEFT JOIN books c ON c.id = b.id) ON b.author_id = a.id;

-- name: LeftNestedRightJoin :many
SELECT a.name, b.title, c.title
FROM authors a
LEFT JOIN (books b RIGHT JOIN books c ON c.id = b.id) ON b.author_id = a.id;

-- name: RightNestedLeftJoin :many
SELECT a.name, b.title, c.title
FROM authors a
RIGHT JOIN (books b LEFT JOIN books c ON c.id = b.id) ON b.author_id = a.id;

-- name: RightNestedInnerJoin :many
SELECT a.name, b.title, c.title
FROM authors a
RIGHT JOIN (books b INNER JOIN books c ON c.id = b.id) ON b.author_id = a.id;

-- name: LeftNestedDeepJoin :many
SELECT a.name, b.title, c.title, d.title
FROM authors a
LEFT JOIN (books b INNER JOIN (books c INNER JOIN books d ON d.id = c.id) ON c.id = b.id) ON b.author_id = a.id;
