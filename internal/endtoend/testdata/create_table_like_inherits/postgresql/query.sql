-- name: GetRiskType :one
SELECT * FROM lookup_risk_type WHERE key = $1;
