CREATE TABLE db_record (
    id INTEGER NOT NULL,
    items STRUCT(a INTEGER)[]
);

CREATE TABLE duck_record (
    id INTEGER NOT NULL,
    dbs STRUCT(a INTEGER)[]
);

CREATE TABLE an_record (
    id INTEGER NOT NULL,
    ys STRUCT(a INTEGER)[]
);
