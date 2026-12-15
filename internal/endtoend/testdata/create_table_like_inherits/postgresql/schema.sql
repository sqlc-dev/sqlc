CREATE TABLE lookup (
    key text PRIMARY KEY,
    parent text
);

CREATE TABLE lookup_risk_type (LIKE lookup INCLUDING ALL) INHERITS (lookup);

-- LIKE copies the NOT NULL of template.note into child. base is the INHERITS
-- parent and must stay nullable.
CREATE TABLE base (id bigint, note text);
CREATE TABLE template (note text NOT NULL);
CREATE TABLE child (LIKE template INCLUDING ALL) INHERITS (base);
