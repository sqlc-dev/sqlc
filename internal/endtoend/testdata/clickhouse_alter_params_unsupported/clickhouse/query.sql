-- name: ModifySetting :exec
ALTER TABLE events MODIFY SETTING max_part_loading_threads = {threads:UInt64};

-- name: DeleteTuple :exec
ALTER TABLE events DELETE WHERE (tenant_id, month) = ({tenant_id:UUID}, {month:UInt32});

-- name: DeleteWithSettings :exec
ALTER TABLE events DELETE WHERE id = {id:UInt64} SETTINGS mutations_sync = {sync:UInt8};

-- name: DropFromTable :exec
ALTER TABLE {table:Identifier} DROP PARTITION {tenant_id:UUID};

-- name: MoveToTable :exec
ALTER TABLE events MOVE PARTITION {tenant_id:UUID} TO TABLE {table:Identifier};
