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

-- name: LeftFullJoin :many
SELECT a.name, b.title, c.title
FROM authors a
LEFT JOIN books b ON b.author_id = a.id
FULL JOIN books c ON c.author_id = a.id;

-- name: InnerFullJoin :many
SELECT a.name, b.title, c.title
FROM authors a
INNER JOIN books b ON b.author_id = a.id
FULL JOIN books c ON c.author_id = a.id;

-- name: RightLeftJoin :many
SELECT a.name, b.title, c.title
FROM authors a
RIGHT JOIN books b ON b.author_id = a.id
LEFT JOIN books c ON c.author_id = a.id;

-- name: FullInnerJoin :many
SELECT a.name, b.title, c.title
FROM authors a
FULL JOIN books b ON b.author_id = a.id
INNER JOIN books c ON c.author_id = a.id;
