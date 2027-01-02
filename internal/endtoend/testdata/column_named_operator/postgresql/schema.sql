-- https://github.com/sqlc-dev/sqlc/issues/4804
CREATE TABLE filters (
  id       int  NOT NULL,
  operator text NOT NULL,
  value    text NOT NULL
);
