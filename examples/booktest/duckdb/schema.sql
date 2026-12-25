CREATE SEQUENCE authors_seq;

CREATE TABLE authors (
          author_id integer PRIMARY KEY DEFAULT nextval('authors_seq'),
          name text NOT NULL DEFAULT ''
);

CREATE INDEX authors_name_idx ON authors(name);

CREATE TYPE book_type AS ENUM (
          'FICTION',
          'NONFICTION'
);

CREATE SEQUENCE books_seq;

CREATE TABLE books (
          book_id integer PRIMARY KEY DEFAULT nextval('books_seq'),
          author_id integer NOT NULL REFERENCES authors(author_id),
          isbn text NOT NULL DEFAULT '' UNIQUE,
          book_type book_type NOT NULL DEFAULT 'FICTION',
          reissued_as book_type,
          title text NOT NULL DEFAULT '',
          year integer NOT NULL DEFAULT 2000,
          available timestamp with time zone NOT NULL DEFAULT current_timestamp,
          tags varchar[] NOT NULL DEFAULT []
);

CREATE INDEX books_title_idx ON books(title, year);
