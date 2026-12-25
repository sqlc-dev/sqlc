CREATE TABLE bar (
    baz String COMMENT 'Column comment',
    qux Int32 COMMENT 'Replaced',
    quux Int32 COMMENT 'Kept'
) ENGINE = MergeTree ORDER BY baz COMMENT 'Table comment';

CREATE TABLE altered (id Int32) ENGINE = MergeTree ORDER BY id;

ALTER TABLE bar COMMENT COLUMN qux 'Column comment from ALTER';
ALTER TABLE bar COMMENT COLUMN IF EXISTS missing 'Ignored';
ALTER TABLE altered ADD COLUMN name String COMMENT 'Added column comment';
ALTER TABLE altered MODIFY COMMENT 'Table comment from ALTER';
