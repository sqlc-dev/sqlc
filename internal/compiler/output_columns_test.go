package compiler_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/compiler"
	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/opts"
)

func compilePostgres(t *testing.T, schema, query string, analyzer config.Analyzer) *compiler.Result {
	t.Helper()
	dir := t.TempDir()
	schemaPath := filepath.Join(dir, "schema.sql")
	queryPath := filepath.Join(dir, "query.sql")
	if err := os.WriteFile(schemaPath, []byte(schema), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(queryPath, []byte(query), 0o600); err != nil {
		t.Fatal(err)
	}

	conf := config.SQL{
		Engine:   config.EnginePostgreSQL,
		Schema:   config.Paths{schemaPath},
		Queries:  config.Paths{queryPath},
		Analyzer: analyzer,
	}
	c, err := compiler.NewCompiler(conf, config.CombinedSettings{}, opts.Parser{})
	if err != nil {
		t.Fatalf("NewCompiler failed: %v", err)
	}
	if err := c.ParseCatalog([]string{schemaPath}); err != nil {
		t.Fatalf("ParseCatalog failed: %v", err)
	}
	if err := c.ParseQueries([]string{queryPath}, opts.Parser{}); err != nil {
		t.Fatalf("ParseQueries failed: %v", err)
	}
	return c.Result()
}

func TestFromColumnAliases(t *testing.T) {
	t.Parallel()

	modes := []struct {
		name     string
		analyzer config.Analyzer
	}{
		{name: "legacy", analyzer: config.Analyzer{UseLegacyAnalyzer: true}},
		{name: "core"},
	}

	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			t.Parallel()

			t.Run("cte_values_subquery", func(t *testing.T) {
				schema := `
CREATE TABLE authors (
  id   numeric PRIMARY KEY,
  name text      NOT NULL,
  bio  text
);
`
				query := `
-- name: GetAuthor :one
WITH mp AS (
    SELECT * FROM
        (VALUES (30, 0), (23, 1)) x(age, id)
)
SELECT
    mp.age AS years,
    a.name
FROM
    authors AS a
    LEFT JOIN mp ON mp.id = a.id;
`
				res := compilePostgres(t, schema, query, mode.analyzer)
				if len(res.Queries) != 1 {
					t.Fatalf("expected 1 query, got %d", len(res.Queries))
				}
				cols := res.Queries[0].Columns
				if len(cols) != 2 {
					t.Fatalf("expected 2 columns, got %d", len(cols))
				}
				if cols[0].Name != "years" {
					t.Errorf("col[0].Name = %q, want %q", cols[0].Name, "years")
				}
				if cols[1].Name != "name" {
					t.Errorf("col[1].Name = %q, want %q", cols[1].Name, "name")
				}
			})

			t.Run("cross_join_values", func(t *testing.T) {
				schema := `
CREATE TABLE orders (
  id int PRIMARY KEY,
  total numeric NOT NULL
);
`
				query := `
-- name: Labelled :many
SELECT o.id, e.label, e.n
FROM orders o
CROSS JOIN (VALUES (1, 'one'), (2, 'two')) e (n, label)
WHERE e.n = o.id;
`
				res := compilePostgres(t, schema, query, mode.analyzer)
				if len(res.Queries) != 1 {
					t.Fatalf("expected 1 query, got %d", len(res.Queries))
				}
				cols := res.Queries[0].Columns
				if len(cols) != 3 {
					t.Fatalf("expected 3 columns, got %d", len(cols))
				}
				wantNames := []string{"id", "label", "n"}
				for i, want := range wantNames {
					if cols[i].Name != want {
						t.Errorf("col[%d].Name = %q, want %q", i, cols[i].Name, want)
					}
				}
				if !cols[1].NotNull || !cols[2].NotNull {
					t.Errorf("expected non-null VALUES columns, got label.NotNull=%v n.NotNull=%v", cols[1].NotNull, cols[2].NotNull)
				}
			})

			t.Run("values_nullable_row", func(t *testing.T) {
				schema := `
CREATE TABLE orders (id int PRIMARY KEY);
`
				query := `
-- name: NullableValues :many
SELECT e.n, e.label
FROM (VALUES (1, 'one'), (2, NULL)) e (n, label);
`
				res := compilePostgres(t, schema, query, mode.analyzer)
				cols := res.Queries[0].Columns
				if len(cols) != 2 {
					t.Fatalf("expected 2 columns, got %d", len(cols))
				}
				if !cols[0].NotNull {
					t.Errorf("col[0] (n) should be NotNull")
				}
				if cols[1].NotNull {
					t.Errorf("col[1] (label) should be nullable when a row has NULL")
				}
			})

			t.Run("lateral_values_in_view", func(t *testing.T) {
				schema := `
CREATE TABLE orders (
  id int PRIMARY KEY,
  placed_on date NOT NULL,
  cancelled_on date
);

CREATE VIEW order_events AS
SELECT o.id, e.happened_on, e.event, e.sign
FROM orders o
CROSS JOIN LATERAL (
  VALUES (o.placed_on, 'placed', 1), (o.cancelled_on, 'cancelled', -1)
) e (happened_on, event, sign);
`
				query := `
-- name: ListOrderEvents :many
SELECT id, happened_on, event, sign FROM order_events;
`
				res := compilePostgres(t, schema, query, mode.analyzer)
				if len(res.Queries) != 1 {
					t.Fatalf("expected 1 query, got %d", len(res.Queries))
				}
				cols := res.Queries[0].Columns
				wantNames := []string{"id", "happened_on", "event", "sign"}
				if len(cols) != len(wantNames) {
					t.Fatalf("expected %d columns, got %d", len(wantNames), len(cols))
				}
				for i, want := range wantNames {
					if cols[i].Name != want {
						t.Errorf("col[%d].Name = %q, want %q", i, cols[i].Name, want)
					}
				}
			})

			t.Run("table_alias_colnames", func(t *testing.T) {
				schema := `
CREATE TABLE authors (
  id   bigint PRIMARY KEY,
  name text   NOT NULL,
  bio  text
);
`
				query := `
-- name: ListRenamedAuthors :many
SELECT a.author_id, a.author_name
FROM authors AS a(author_id, author_name, author_bio);
`
				res := compilePostgres(t, schema, query, mode.analyzer)
				cols := res.Queries[0].Columns
				if len(cols) != 2 {
					t.Fatalf("expected 2 columns, got %d", len(cols))
				}
				if cols[0].Name != "author_id" || cols[1].Name != "author_name" {
					t.Errorf("got columns [%q, %q], want [author_id, author_name]", cols[0].Name, cols[1].Name)
				}
			})
		})
	}
}
