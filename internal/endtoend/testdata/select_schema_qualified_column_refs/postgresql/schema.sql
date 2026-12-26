CREATE SCHEMA app;

CREATE TABLE app.tbl (
  id   int  NOT NULL,
  name text NOT NULL
);

CREATE TABLE public.other (
  id int NOT NULL
);

CREATE MATERIALIZED VIEW app.mat_view AS
SELECT app.tbl.id
FROM app.tbl
GROUP BY app.tbl.id;
