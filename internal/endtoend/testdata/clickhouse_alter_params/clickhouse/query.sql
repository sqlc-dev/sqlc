-- name: DropTenant :exec
ALTER TABLE events DROP PARTITION {tenant_id:UUID};

-- name: DeleteTenant :exec
ALTER TABLE events DELETE WHERE tenant_id = {tenant_id:UUID};

-- name: ReplaceTenant :exec
ALTER TABLE events REPLACE PARTITION {tenant_id:UUID} FROM events_staging;

-- name: DropPartitionID :exec
ALTER TABLE events DROP PARTITION ID {partition_id:String};

-- name: DropTenantMonth :exec
ALTER TABLE visits DROP PARTITION ({tenant_id:UUID}, {month:UInt32});

-- name: DropTenantMonthTuple :exec
ALTER TABLE visits DROP PARTITION tuple({tenant_id:UUID}, {month:UInt32});

-- name: RenameInTenant :exec
ALTER TABLE events UPDATE name = {name:String} IN PARTITION {tenant_id:UUID} WHERE id = {id:UInt64} AND name != {name:String};

-- name: DeleteInTenant :exec
ALTER TABLE events DELETE IN PARTITION {tenant_id:UUID} WHERE id IN ({first:UInt64}, {second:UInt64});

-- name: DeleteAndRename :exec
ALTER TABLE events DELETE WHERE id = {id:UInt64}, UPDATE name = {name:String} WHERE month = {month:UInt32};

-- name: DeletePositional :exec
ALTER TABLE events DELETE WHERE id = ? AND month < ?;

-- name: UpdatePositional :exec
ALTER TABLE events UPDATE name = ?, month = ? WHERE id = ?;

-- name: UpdateArg :exec
ALTER TABLE events UPDATE name = sqlc.arg(new_name) WHERE name = sqlc.arg(old_name);

-- name: DropPositional :exec
ALTER TABLE events DROP PARTITION ?;

-- name: DropAll :exec
ALTER TABLE events DROP PARTITION ALL;

-- name: AddColumn :exec
ALTER TABLE events ADD COLUMN note String;

-- name: DeletePartitionID :exec
ALTER TABLE events DELETE WHERE _partition_id = {partition_id:String};

-- name: RenameInPart :exec
ALTER TABLE events UPDATE name = ? WHERE _part = ?;

-- name: DropUndeclared :exec
ALTER TABLE undeclared DROP PARTITION '2024';

-- name: DropUndeclaredParam :exec
ALTER TABLE undeclared DROP PARTITION {month:UInt32};

-- name: LightweightDeletePartitionID :exec
DELETE FROM events WHERE _partition_id = ?;
