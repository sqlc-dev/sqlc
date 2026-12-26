package schema_test

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/core/analyzer"
	coreschema "github.com/sqlc-dev/sqlc/internal/core/schema"
	"github.com/sqlc-dev/sqlc/internal/engine/postgresql"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func TestApplyCreateSchemaElements(t *testing.T) {
	cat, err := core.New(postgresql.Dialect())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })

	p := postgresql.NewParser()
	stmts, err := p.Parse(strings.NewReader(`
CREATE SCHEMA s
  CREATE TABLE a (id int NOT NULL)
  CREATE TABLE b (id int NOT NULL, a_id int NOT NULL)
  CREATE VIEW v AS SELECT id FROM s.a;
CREATE SCHEMA empty_s;
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range stmts {
		if err := coreschema.Apply(cat, stmt.Raw); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := cat.NamespaceOID("empty_s"); err != nil {
		t.Fatalf("expected namespace empty_s to exist: %v", err)
	}

	qStmts, err := p.Parse(strings.NewReader(`
SELECT b.id, b.a_id FROM s.a JOIN s.b ON a.id = b.a_id;
SELECT id FROM s.v;
`))
	if err != nil {
		t.Fatal(err)
	}

	for i, stmt := range qStmts {
		sel, ok := stmt.Raw.Stmt.(*ast.SelectStmt)
		if !ok {
			t.Fatalf("query %d: got %T, want *ast.SelectStmt", i, stmt.Raw.Stmt)
		}
		res, err := analyzer.Prepare(cat, sel)
		if err != nil {
			t.Fatalf("query %d failed: %v", i, err)
		}
		if i == 0 && len(res.Columns) != 2 {
			t.Fatalf("query 0: got %d columns, want 2", len(res.Columns))
		}
		if i == 1 && len(res.Columns) != 1 {
			t.Fatalf("query 1: got %d columns, want 1", len(res.Columns))
		}
	}
}
