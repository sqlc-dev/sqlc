-- name: ListEventParts :many
SELECT _part, _partition_id, _part_offset, id FROM events;

-- name: ListAllVirtual :many
SELECT _part_index, _part_starting_offset, _part_uuid, _sample_factor, _part_granule_offset, _part_data_version, _disk_name, _row_exists, _block_number, _block_offset FROM events;

-- name: ListQualifiedVersionParts :many
SELECT v._part, v.version FROM versions v ORDER BY v._part;

-- name: ListNoteParts :many
SELECT _part FROM notes;

-- name: ListEventsInPartition :many
SELECT * FROM events WHERE _partition_id = ?;

-- name: ListParts :many
SELECT _part FROM parts;
