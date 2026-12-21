CREATE TABLE db_record (
    id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL,
    items STRUCT(a INTEGER)[]
);
