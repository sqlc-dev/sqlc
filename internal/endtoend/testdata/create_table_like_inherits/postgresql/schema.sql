CREATE TABLE lookup (
    key text PRIMARY KEY,
    parent text
);

CREATE TABLE lookup_risk_type (LIKE lookup INCLUDING ALL) INHERITS (lookup);

-- base is the INHERITS parent and must stay nullable.
CREATE TABLE base (id bigint, note text);
CREATE TABLE template (note text NOT NULL);
CREATE TABLE child (LIKE template INCLUDING ALL) INHERITS (base);
ALTER TABLE base RENAME COLUMN note TO memo;

-- ALTER TABLE on an INHERITS parent also changes its children.
CREATE TABLE parent (id bigint NOT NULL, count int NOT NULL, label text NOT NULL);
CREATE TABLE parent_child (LIKE parent INCLUDING ALL) INHERITS (parent);
CREATE TABLE plain_child () INHERITS (parent);
ALTER TABLE parent ALTER COLUMN count TYPE bigint;
ALTER TABLE parent RENAME COLUMN label TO title;
