CREATE TABLE authors (
    id bigserial PRIMARY KEY,
    name text NOT NULL,
    nick varchar(20),
    code char(3),
    avatar bytea
);
