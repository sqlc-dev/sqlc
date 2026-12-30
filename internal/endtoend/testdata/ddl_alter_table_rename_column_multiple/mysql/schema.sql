CREATE TABLE users (
    id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    label TEXT
);
ALTER TABLE users
    RENAME COLUMN name TO display_name,
    RENAME COLUMN label TO display_label;

-- Renames mixed with other changes, the table's own name included.
CREATE TABLE posts (
    id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    body TEXT,
    views INT NOT NULL
);
ALTER TABLE posts
    ADD COLUMN created_at DATETIME NOT NULL,
    RENAME TO articles,
    RENAME COLUMN title TO headline,
    DROP COLUMN views,
    RENAME COLUMN body TO content;
