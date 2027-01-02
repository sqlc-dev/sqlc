-- https://github.com/sqlc-dev/sqlc/issues/4857
CREATE TABLE rules (
  id      int    NOT NULL,
  exclude text[] NOT NULL DEFAULT '{}'
);

CREATE TABLE filters (id int NOT NULL);
ALTER TABLE filters ADD exclude int;

-- EXCLUDE still starts an exclusion constraint
CREATE TABLE bookings (
  room   int       NOT NULL,
  during tstzrange NOT NULL,
  EXCLUDE USING gist (during WITH &&)
);
