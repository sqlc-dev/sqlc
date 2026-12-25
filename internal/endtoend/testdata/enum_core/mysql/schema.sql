CREATE TABLE users (
    id    INTEGER PRIMARY KEY,
    size  ENUM('small', 'medium') NOT NULL,
    alt   ENUM('small', 'medium'),
    perms SET('read', 'write') NOT NULL
);

CREATE VIEW user_sizes AS SELECT id, size AS user_size FROM users;

CREATE VIEW sizes AS SELECT user_size FROM user_sizes;
