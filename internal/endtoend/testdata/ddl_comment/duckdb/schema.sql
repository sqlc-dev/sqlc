CREATE SCHEMA foo;
CREATE TYPE mood AS ENUM ('sad', 'ok');
CREATE TABLE foo.bar (baz text NOT NULL, qux integer, feeling mood);
CREATE VIEW bar_views AS SELECT baz FROM foo.bar;

COMMENT ON TABLE foo.bar IS 'Table comment';
COMMENT ON COLUMN foo.bar.baz IS 'Column comment, and it''s quoted';
COMMENT ON COLUMN foo.bar.qux IS 'Taken back';
COMMENT ON COLUMN foo.bar.qux IS NULL;
COMMENT ON VIEW bar_views IS 'View comment';
COMMENT ON TYPE mood IS 'Enum comment';
