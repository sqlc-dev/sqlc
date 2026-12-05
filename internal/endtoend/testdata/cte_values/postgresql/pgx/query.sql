-- name: SaleStatus :many
WITH w_pending_sale_status AS (
    SELECT * FROM
    (VALUES ('SAVED'), ('IDLE'), ('IN PROGRESS'), ('HELD'))
    AS pending_sale_status(status)
)
SELECT status FROM w_pending_sale_status;

-- name: StatusDetails :many
WITH status_details AS (
    SELECT * FROM
    (VALUES ('SAVED', 1, NULL), ('IDLE', NULL, true))
    AS v(status, rank, active)
)
SELECT status, rank, active FROM status_details;

-- name: DirectValuesCTE :many
WITH codes(code, label) AS (
    VALUES (1, 'one'), (2, 'two')
)
SELECT * FROM codes;

-- name: UnnamedValuesColumns :many
SELECT * FROM (VALUES ('alpha', 10), ('beta', 20)) AS v;

-- name: RenamedSubqueryColumns :many
SELECT * FROM (SELECT id, name FROM items) AS renamed(item_id, item_name);
