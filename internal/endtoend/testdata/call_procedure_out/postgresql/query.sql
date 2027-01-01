-- name: OutNull :one
CALL create_todo(sqlc.arg(task)::text, NULL);

-- name: OutCastNull :one
CALL create_todo(sqlc.arg(task)::text, NULL::int);

-- name: OutParam :one
CALL create_todo(sqlc.arg(task)::text, sqlc.arg(id)::int);

-- name: InOut :one
CALL create_todo($1, $2, NULL, $3);

-- name: InOutDefault :one
CALL create_todo($1, $2, NULL);

-- name: InOutNamed :one
CALL create_todo(p_tags => NULL, p_count => $1, p_task => $2);

-- name: Variadic :exec
CALL add_tags($1, sqlc.arg(first), sqlc.arg(second));

-- name: UnnamedOut :one
CALL unnamed_out(NULL, NULL);

-- name: Qualified :one
CALL app.create_todo($1, NULL);
