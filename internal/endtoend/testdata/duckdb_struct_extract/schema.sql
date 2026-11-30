CREATE TABLE transactions (
    id VARCHAR NOT NULL,
    items STRUCT(type VARCHAR, amount INTEGER)[]
);

CREATE TABLE items (
    id INTEGER NOT NULL,
    info STRUCT(
        Label VARCHAR,
        details STRUCT(active BOOLEAN),
        "É" BIGINT,
        "é" SMALLINT,
        "full, ""name""" VARCHAR
    ) NOT NULL
);
