CREATE TABLE events (
  id integer NOT NULL,
  kind text NOT NULL
) PARTITION BY LIST (kind);

CREATE TABLE events_default PARTITION OF events (kind DEFAULT 'other') DEFAULT;
