-- name: ListPeople :many
SELECT * FROM people;

-- name: MovePerson :exec
UPDATE people SET home = $1, work = $2 WHERE id = $3;

-- name: Fields :many
SELECT (home).street,
       (home)."Zip",
       (home).at,
       ((home).at).lat,
       (home).at.zone,
       (home).tags,
       (home).tags[1] AS first_tag,
       trail[1].lng
FROM people
WHERE (home).street = @street;
