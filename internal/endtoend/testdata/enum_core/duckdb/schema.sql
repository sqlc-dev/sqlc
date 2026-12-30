CREATE TYPE mood AS ENUM ('sad', 'ok', 'very happy');
CREATE SCHEMA hr;
CREATE TYPE hr.level AS ENUM ('junior', 'senior');
CREATE TYPE leftover AS ENUM ('a', 'b');

CREATE TABLE people (
  id integer PRIMARY KEY,
  feeling mood NOT NULL,
  previous mood,
  history mood[] NOT NULL,
  level hr.level,
  size ENUM ('small', 'large') NOT NULL,
  flags ENUM ('new', 'old')[]
);

-- Dropping a type with CASCADE drops the tables that use it.
CREATE TABLE leftovers (id integer NOT NULL, kind leftover);
CREATE TABLE leftover_lists (id integer NOT NULL, kinds leftover[]);
DROP TYPE leftover CASCADE;
DROP TYPE IF EXISTS never_there;

CREATE VIEW feelings AS SELECT id, feeling, size FROM people;
