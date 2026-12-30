-- name: CallFunctions :one
SELECT extension_func(id, label => $1, size => $2::int) FROM foo;
