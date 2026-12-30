-- name: ListAccounts :many
SELECT * FROM accounts;

-- name: ListLeftovers :many
SELECT * FROM leftovers;

-- name: ViewByRole :many
SELECT * FROM account_roles WHERE role = $1 AND 'ok' = ANY(moods);

-- name: ByStates :many
SELECT id FROM accounts
WHERE state = ANY($1::"Billing"."State"[]) AND moods @> $2;

-- name: CreateAccount :exec
INSERT INTO accounts (id, role, alt, moods, state, level)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: Expressions :many
SELECT same_mood($1) AS same,
       coalesce(alt, 'Admin') AS alt_or_admin,
       unnest(moods) AS one_mood,
       moods[1] AS first_mood
FROM accounts;
