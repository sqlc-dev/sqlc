CREATE TABLE bar (baz text NOT NULL, qux integer);
CREATE VIEW bar_views AS SELECT baz, qux FROM bar;
CREATE MATERIALIZED VIEW bar_names AS SELECT baz FROM bar;
CREATE TABLE bar_copies AS SELECT baz FROM bar;
CREATE TYPE spot AS (x integer, y integer);

COMMENT ON TABLE bar IS 'Table comment';
COMMENT ON COLUMN bar.baz IS 'Column comment';
COMMENT ON COLUMN bar.qux IS 'Taken back';
COMMENT ON COLUMN bar.qux IS NULL;

-- A view's columns have comments of their own.
COMMENT ON VIEW bar_views IS 'View comment';
COMMENT ON COLUMN bar_views.qux IS 'View column comment';
COMMENT ON MATERIALIZED VIEW bar_names IS 'Materialized view comment';
COMMENT ON TABLE bar_copies IS 'Copied table comment';

-- Comments on what has no model are left alone.
COMMENT ON COLUMN spot.x IS 'Field comment';

-- A comment stays with what it is about.
ALTER TABLE bar RENAME COLUMN baz TO name;
ALTER TABLE bar_copies RENAME TO bar_clones;
