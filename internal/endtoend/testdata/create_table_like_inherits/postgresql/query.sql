-- name: GetRiskType :one
SELECT * FROM lookup_risk_type WHERE key = $1;

-- name: GetBase :one
SELECT * FROM base LIMIT 1;

-- name: GetTemplate :one
SELECT * FROM template LIMIT 1;

-- name: GetChild :one
SELECT * FROM child LIMIT 1;

-- name: GetParentChild :one
SELECT id, count, title FROM parent_child LIMIT 1;

-- name: GetPlainChild :one
SELECT id, count, title FROM plain_child LIMIT 1;
