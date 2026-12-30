-- name: InsertFoo :exec
INSERT INTO foo (a) VALUES (?) UNION SELECT 1;
