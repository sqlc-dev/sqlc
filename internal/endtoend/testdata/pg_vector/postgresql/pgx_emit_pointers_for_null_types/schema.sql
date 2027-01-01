CREATE EXTENSION IF NOT EXISTS "vector";

CREATE TABLE items (
    id bigserial PRIMARY KEY,
    nullable_embedding vector(3),
    required_embedding vector(3) NOT NULL,
    embeddings vector(3)[]
);
