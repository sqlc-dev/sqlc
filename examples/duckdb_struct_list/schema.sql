CREATE TABLE transactions (
  id VARCHAR NOT NULL,
  items STRUCT(type VARCHAR, amount INTEGER)[]
);

CREATE TABLE events (
  id VARCHAR NOT NULL,
  entries STRUCT(user_id INTEGER, "first-name" VARCHAR, "2nd" INTEGER, meta STRUCT(note VARCHAR))[]
);
