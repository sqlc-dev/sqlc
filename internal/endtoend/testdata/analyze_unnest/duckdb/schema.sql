CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[],
  nums INTEGER[],
  flags BOOLEAN[]
);
