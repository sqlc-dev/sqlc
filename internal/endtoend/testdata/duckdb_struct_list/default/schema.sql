CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[]
);

CREATE TABLE events (
  id VARCHAR NOT NULL,
  entries STRUCT(user_id INTEGER, "first-name" VARCHAR, "2nd" INTEGER, meta STRUCT(created_at TIMESTAMP, note VARCHAR))[],
  fixed_items STRUCT(code VARCHAR)[2],
  batches STRUCT(val BIGINT)[][]
);

CREATE TABLE get_foo (
  id VARCHAR NOT NULL,
  "rows" STRUCT(a INTEGER)[]
);
