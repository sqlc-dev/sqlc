-- name: MissingOut :one
CALL create_todo($1);

-- name: TooMany :one
CALL create_todo($1, NULL, NULL);

-- name: UnknownName :one
CALL create_todo(p_task => $1, p_other => NULL);
