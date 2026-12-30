package compiler

import (
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

// queryScope is one statement of a query and the statement it is nested in.
// The tables a statement reads from, including CTEs and derived tables, are
// the ones a column reference inside it can name.
type queryScope struct {
	stmt   ast.Node
	parent *queryScope

	loaded bool
	tables []*Table
	err    error
}

// columnScopes records the innermost scope of every column reference in a
// query.
type columnScopes map[*ast.ColumnRef]*queryScope

func findColumnScopes(root ast.Node) columnScopes {
	scopes := columnScopes{}
	astutils.Walk(scopeVisitor{scopes: scopes}, root)
	return scopes
}

type scopeVisitor struct {
	scopes columnScopes
	scope  *queryScope
}

func (v scopeVisitor) Visit(node ast.Node) astutils.Visitor {
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		v.scope = &queryScope{stmt: n, parent: v.scope}
	case *ast.ColumnRef:
		v.scopes[n] = v.scope
	}
	return v
}

func (c *Compiler) scopeTables(qc *QueryCatalog, s *queryScope) ([]*Table, error) {
	if s.loaded {
		return s.tables, s.err
	}
	s.loaded = true
	s.tables, s.err = c.sourceTables(qc, s.stmt)
	// sourceTables leaves out the USING clause of a DELETE, since those tables
	// don't take part in expanding RETURNING *.
	if del, ok := s.stmt.(*ast.DeleteStmt); ok && s.err == nil && del.UsingClause != nil {
		var using []*Table
		using, s.err = c.sourceTables(qc, &ast.SelectStmt{FromClause: del.UsingClause})
		s.tables = append(s.tables, using...)
	}
	return s.tables, s.err
}

// findScopedColumn resolves a column reference the way a database does: the
// innermost statement with a matching column wins. It returns nil when no
// scope has the column, when a scope has more than one, or when the tables of
// a scope can't be determined.
func (c *Compiler) findScopedColumn(qc *QueryCatalog, scope *queryScope, ref *ast.ColumnRef) *Column {
	if qc == nil {
		return nil
	}
	var schema, alias, name string
	switch parts := stringSlice(ref.Fields); len(parts) {
	case 1:
		name = parts[0]
	case 2:
		alias, name = parts[0], parts[1]
	case 3:
		schema, alias, name = parts[0], parts[1], parts[2]
	default:
		return nil
	}
	for s := scope; s != nil; s = s.parent {
		tables, err := c.scopeTables(qc, s)
		if err != nil {
			return nil
		}
		var found *Column
		for _, t := range tables {
			if alias != "" && t.Rel.Name != alias {
				continue
			}
			if schema != "" {
				tableSchema := t.Rel.Schema
				if tableSchema == "" {
					tableSchema = c.catalog.DefaultSchema
				}
				if tableSchema != schema {
					continue
				}
			}
			for _, col := range t.Columns {
				if col.Name != name {
					continue
				}
				if found != nil {
					return nil
				}
				found = col
			}
		}
		if found != nil {
			return found
		}
	}
	return nil
}
