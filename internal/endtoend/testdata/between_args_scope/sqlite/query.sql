-- name: SearchIntersectingWorklogs :many
SELECT * FROM worklogs
WHERE sqlc.arg(start) BETWEEN started_at AND finished_at;

-- name: BetweenOnExpression :many
SELECT * FROM worklogs
WHERE finished_at - started_at BETWEEN ? AND ?;
