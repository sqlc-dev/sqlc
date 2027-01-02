-- name: ByLeadingDigit :many
SELECT id FROM t WHERE `1st` = ?;

-- name: BySymbol :many
SELECT id FROM t WHERE `*` = ?;
