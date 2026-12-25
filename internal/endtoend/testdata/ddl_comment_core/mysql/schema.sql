CREATE TABLE bar (
    baz text COMMENT 'Column comment',
    id integer NOT NULL COMMENT 'Replaced'
) COMMENT = 'Replaced';

ALTER TABLE bar COMMENT = 'Table comment from ALTER';
ALTER TABLE bar MODIFY COLUMN id bigint NOT NULL COMMENT 'Column comment from ALTER';
ALTER TABLE bar ADD COLUMN qux integer COMMENT 'Added column comment';
