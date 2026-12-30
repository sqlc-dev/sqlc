-- name: ColonParams :many
SELECT id FROM users WHERE name = :name AND age > :min_age;

-- name: DollarParam :one
SELECT id FROM users WHERE name = $name;

-- name: RepeatedParam :many
SELECT id FROM users WHERE name = :name OR age = length(:name);

-- name: InsertUser :exec
INSERT INTO users (name, age) VALUES (:name, :age);

-- name: PageUsers :many
SELECT id FROM users ORDER BY id LIMIT :page_size OFFSET :page_start;

-- name: NamedThenBare :many
SELECT id FROM users WHERE age > @min_age AND name = ?;

-- name: BareThenNamed :many
SELECT id FROM users WHERE age > ? AND name = :name;

-- name: SliceNamedAndBare :many
SELECT id FROM users WHERE id IN (sqlc.slice(ids)) AND age > :min_age AND name = ?;
