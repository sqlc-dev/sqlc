CREATE SCHEMA archive;
CREATE TABLE public.items (id integer NOT NULL, name text NOT NULL);
CREATE TABLE archive.items (id bigint NOT NULL, name varchar(20), archived_at timestamptz NOT NULL);
