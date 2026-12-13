CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[],
  nested STRUCT(a INTEGER, inner_s STRUCT(x VARCHAR, y DOUBLE))[],
  list_in_struct STRUCT(k VARCHAR, vals INTEGER[])[],
  point STRUCT(a INTEGER, b VARCHAR)
);
