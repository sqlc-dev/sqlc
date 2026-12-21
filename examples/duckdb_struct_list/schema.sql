CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[]
);

CREATE TABLE events (
  id VARCHAR NOT NULL,
  entries STRUCT(user_id INTEGER, "first-name" VARCHAR, "2nd" INTEGER, meta STRUCT(note VARCHAR))[]
);

CREATE TABLE receipts (
  id INTEGER NOT NULL,
  tx_id VARCHAR NOT NULL,
  label VARCHAR NOT NULL,
  amount INTEGER NOT NULL,
  lines STRUCT(type VARCHAR, amount INTEGER)[] NOT NULL
);
