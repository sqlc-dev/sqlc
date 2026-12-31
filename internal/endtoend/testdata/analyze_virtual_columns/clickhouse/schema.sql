CREATE TABLE events (
    id UInt64,
    name String
) ENGINE = MergeTree ORDER BY id;

CREATE TABLE versions (
    id UInt64,
    version UInt32
) ENGINE = ReplacingMergeTree(version) ORDER BY id;

-- No engine makes a MergeTree table.
CREATE TABLE notes (
    id UInt64
) ORDER BY id;

-- A table of another engine can declare a column under the same name.
CREATE TABLE parts (
    _part UInt32
) ENGINE = Memory;
