CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[]
);

CREATE TABLE transaction_item (
  id VARCHAR NOT NULL
);

CREATE TABLE unused_records (
  id VARCHAR NOT NULL,
  items STRUCT(name VARCHAR)[]
);

CREATE TABLE get_foo (
  id VARCHAR NOT NULL,
  events STRUCT(wrong VARCHAR)[]
);
