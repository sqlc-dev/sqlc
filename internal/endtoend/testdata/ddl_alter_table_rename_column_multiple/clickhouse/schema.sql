CREATE TABLE users (
    id UInt64,
    name String,
    label Nullable(String)
) ENGINE = MergeTree ORDER BY id;

ALTER TABLE users
    RENAME COLUMN name TO display_name,
    RENAME COLUMN label TO display_label;

-- Renames mixed with other changes, before and after them.
CREATE TABLE posts (
    id UInt64,
    title String,
    body Nullable(String),
    views UInt32
) ENGINE = MergeTree ORDER BY id;

ALTER TABLE posts
    ADD COLUMN created_at DateTime,
    RENAME COLUMN title TO headline,
    DROP COLUMN views,
    RENAME COLUMN body TO content,
    COMMENT COLUMN content 'Renamed from body';

-- A column can take a name that an earlier rename gave up.
CREATE TABLE points (
    id UInt64,
    x UInt8,
    y String
) ENGINE = MergeTree ORDER BY id;

ALTER TABLE points
    RENAME COLUMN y TO label,
    RENAME COLUMN x TO y;

-- A rename on its own.
ALTER TABLE points RENAME COLUMN label TO caption;
