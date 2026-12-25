CREATE SCHEMA "Billing";

CREATE TYPE "UserRole" AS ENUM ('Admin', 'User');
CREATE TYPE mood AS ENUM ('sad', 'ok');
CREATE TYPE "Billing"."State" AS ENUM ('open', 'paid');
CREATE TYPE level AS ENUM ('low', 'high');
CREATE TYPE gone AS ENUM ('x');

CREATE TABLE accounts (
    id    INTEGER PRIMARY KEY,
    role  "UserRole" NOT NULL,
    alt   "UserRole",
    moods mood[] NOT NULL,
    state "Billing"."State" NOT NULL,
    level level NOT NULL
);

CREATE TABLE leftovers (
    id INTEGER PRIMARY KEY,
    a  gone,
    b  gone[]
);

CREATE FUNCTION same_mood(m mood) RETURNS mood AS $$ SELECT m $$ LANGUAGE sql;

CREATE VIEW account_roles AS SELECT id, role, moods FROM accounts;

ALTER TYPE mood ADD VALUE 'meh' BEFORE 'ok';
ALTER TYPE mood ADD VALUE IF NOT EXISTS 'ok';
ALTER TYPE mood ADD VALUE 'great' AFTER 'ok';
ALTER TYPE "UserRole" RENAME VALUE 'User' TO 'Member';
COMMENT ON TYPE mood IS 'How it feels';

-- The columns keep the renamed type, and the name is free for another.
ALTER TYPE mood RENAME TO feeling;
CREATE TYPE mood AS ENUM ('other');
ALTER TABLE accounts ADD COLUMN other mood[];

ALTER TYPE level SET SCHEMA "Billing";

-- Takes the columns that have the type with it.
DROP TYPE gone CASCADE;
DROP TYPE IF EXISTS never_was;
