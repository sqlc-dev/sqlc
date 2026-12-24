CREATE TABLE accounts (
    id    INTEGER PRIMARY KEY,
    role  "UserRole" NOT NULL,
    prev  "UserRole"[] NOT NULL,
    moods app.mood[] NOT NULL
);
