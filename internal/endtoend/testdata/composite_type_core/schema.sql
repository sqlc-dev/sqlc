CREATE TYPE zone AS ENUM ('north', 'south');

CREATE TYPE point_2d AS (
    lat  DOUBLE PRECISION,
    lng  DOUBLE PRECISION,
    zone zone
);

CREATE TYPE "Address" AS (
    street TEXT,
    "Zip"  INTEGER,
    at     point_2d,
    tags   TEXT[]
);

CREATE TABLE people (
    id    INTEGER PRIMARY KEY,
    home  "Address" NOT NULL,
    work  "Address",
    trail point_2d[] NOT NULL
);
