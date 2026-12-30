-- name: UpdateFromDerivedCte :exec
UPDATE accounts
SET balance = sub.total
FROM (
    WITH totals AS (
        SELECT account_id, sum(amount)::bigint AS total
        FROM ledger
        WHERE amount > @min_amount::bigint
        GROUP BY account_id
    )
    SELECT account_id, total FROM totals
) AS sub
WHERE accounts.id = sub.account_id;

-- name: SelectFromDerivedCte :many
SELECT t.id, t.note
FROM (
    WITH recent AS (
        SELECT id, note FROM ledger WHERE account_id = $1
    )
    SELECT id, note FROM recent
) AS t;

-- name: SelectInCte :many
SELECT id, owner
FROM accounts
WHERE id IN (
    WITH big AS (
        SELECT account_id FROM ledger WHERE amount > $1
    )
    SELECT account_id FROM big
);

-- name: DeleteInCte :exec
DELETE FROM ledger_archive
WHERE id IN (
    WITH stale AS (
        SELECT id FROM ledger WHERE account_id = $1
    )
    SELECT id FROM stale
);

-- name: NestedCte :many
WITH outer_cte AS (
    WITH inner_cte AS (
        SELECT account_id, amount FROM ledger WHERE amount < $1
    )
    SELECT account_id, amount FROM inner_cte
)
SELECT account_id, amount FROM outer_cte;

-- A CTE nested in a sublink that reuses a real table's name must not hide
-- that table: the outer query still reads ledger.note and ledger.amount.
-- name: ShadowRealTable :many
SELECT l.id, l.note, l.amount FROM ledger l
WHERE l.id IN (
    WITH ledger AS (
        SELECT id FROM ledger_archive WHERE note IS NOT NULL
    )
    SELECT id FROM ledger
);

-- name: ShadowRealTableNoRef :many
SELECT id, owner, balance FROM accounts
WHERE EXISTS (
    WITH accounts AS (SELECT 1 AS x)
    SELECT 1 FROM ledger
);
