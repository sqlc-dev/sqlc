CREATE TABLE lookup (
    key text PRIMARY KEY,
    parent text
);

CREATE TABLE lookup_risk_type (LIKE lookup INCLUDING ALL) INHERITS (lookup);
