package compiler

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
	"github.com/sqlc-dev/sqlc/internal/sql/preprocess"
)

type QueryCatalog struct {
	catalog *catalog.Catalog
	ctes    map[string]*Table
	embeds  preprocess.EmbedSet
}

func (comp *Compiler) buildQueryCatalog(c *catalog.Catalog, node ast.Node, embeds preprocess.EmbedSet) (*QueryCatalog, error) {
	var with *ast.WithClause
	switch n := node.(type) {
	case *ast.DeleteStmt:
		with = n.WithClause
	case *ast.InsertStmt:
		if selectStmt, ok := n.SelectStmt.(*ast.SelectStmt); ok && selectStmt.WithClause != nil {
			with = selectStmt.WithClause
		} else {
			with = n.WithClause
		}
	case *ast.UpdateStmt:
		with = n.WithClause
	case *ast.SelectStmt:
		with = n.WithClause
	default:
		with = nil
	}
	qc := &QueryCatalog{catalog: c, ctes: map[string]*Table{}, embeds: embeds}
	st := &cteState{
		seen:      map[*ast.WithClause]struct{}{},
		topLevel:  map[string]struct{}{},
		ambiguous: map[string]struct{}{},
	}
	if with != nil {
		// Collect the statement's own CTE names up front so nested CTEs
		// declared inside an earlier CTE body cannot shadow them.
		for _, item := range with.Ctes.Items {
			if cte, ok := item.(*ast.CommonTableExpr); ok {
				st.topLevel[*cte.Ctename] = struct{}{}
			}
		}
		if err := comp.addCTEs(qc, with, st, false); err != nil {
			return nil, err
		}
	}
	// A WITH clause can also hang off a derived table, a sublink, an
	// INSERT's inner SELECT or another CTE's body. Register those as well.
	var err error
	astutils.Search(node, func(n ast.Node) bool {
		if w, ok := n.(*ast.WithClause); ok && err == nil {
			err = comp.addCTEs(qc, w, st, true)
		}
		return false
	})
	if err != nil {
		return nil, err
	}
	return qc, nil
}

// cteState tracks CTE registration across one buildQueryCatalog call.
type cteState struct {
	seen      map[*ast.WithClause]struct{} // clauses already registered
	topLevel  map[string]struct{}          // names declared by the statement's own WITH
	ambiguous map[string]struct{}          // nested names declared more than once
}

// hasTable reports whether any schema of the catalog has a table called
// name. QueryCatalog.GetTable matches CTEs by bare name and ignores the
// schema, so a CTE with that name would hide the table everywhere.
func hasTable(c *catalog.Catalog, name string) bool {
	for _, s := range c.Schemas {
		for _, t := range s.Tables {
			if t.Rel.Name == name {
				return true
			}
		}
	}
	return false
}

// addCTEs registers the CTEs of one WITH clause in qc. WITH clauses nested
// in a CTE's body are registered first because the CTE's output columns can
// depend on them. st.seen guards against registering a clause twice.
//
// nested is false for the statement's own WITH clause, whose CTEs are always
// registered. CTE names are not scoped here, so a nested CTE (one declared
// in a subquery or another CTE's body) never shadows a top-level CTE or a
// catalog table, and a name declared by more than one nested clause is left
// unresolved rather than resolved to the wrong columns. Scope-aware
// resolution is tracked in #4159 and #4457.
func (comp *Compiler) addCTEs(qc *QueryCatalog, with *ast.WithClause, st *cteState, nested bool) error {
	if _, ok := st.seen[with]; ok {
		return nil
	}
	st.seen[with] = struct{}{}
	for _, item := range with.Ctes.Items {
		cte, ok := item.(*ast.CommonTableExpr)
		if !ok {
			continue
		}
		name := *cte.Ctename
		if nested {
			if _, ok := st.topLevel[name]; ok {
				continue
			}
			if _, ok := st.ambiguous[name]; ok {
				continue
			}
			if hasTable(qc.catalog, name) {
				continue
			}
			if _, ok := qc.ctes[name]; ok {
				// Declared by an earlier nested clause too: drop it so
				// references fail instead of using the first one's columns.
				delete(qc.ctes, name)
				st.ambiguous[name] = struct{}{}
				continue
			}
		}
		var err error
		astutils.Search(cte.Ctequery, func(n ast.Node) bool {
			if w, ok := n.(*ast.WithClause); ok && err == nil {
				err = comp.addCTEs(qc, w, st, true)
			}
			return false
		})
		if err != nil {
			return err
		}
		cols, err := comp.outputColumns(qc, cte.Ctequery)
		if err != nil {
			return err
		}
		var names []string
		if cte.Aliascolnames != nil {
			for _, item := range cte.Aliascolnames.Items {
				if val, ok := item.(*ast.String); ok {
					names = append(names, val.Str)
				} else {
					names = append(names, "")
				}
			}
		}
		rel := &ast.TableName{Name: name}
		for i := range cols {
			cols[i].Table = rel
			if len(names) > i {
				cols[i].Name = names[i]
			}
		}
		// A body-nested clause of this CTE may have registered the same
		// name; only an inner nested CTE can have, and it is a duplicate.
		if _, ok := qc.ctes[name]; ok && nested {
			delete(qc.ctes, name)
			st.ambiguous[name] = struct{}{}
			continue
		}
		qc.ctes[name] = &Table{
			Rel:     rel,
			Columns: cols,
		}
	}
	return nil
}

func ConvertColumn(rel *ast.TableName, c *catalog.Column) *Column {
	return &Column{
		Table:     rel,
		Name:      c.Name,
		DataType:  dataType(&c.Type),
		NotNull:   c.IsNotNull,
		Unsigned:  c.IsUnsigned,
		IsArray:   c.IsArray,
		ArrayDims: c.ArrayDims,
		Type:      &c.Type,
		Length:    c.Length,
		source:    &columnSource{table: rel, name: c.Name},
	}
}

func (qc QueryCatalog) GetTable(rel *ast.TableName) (*Table, error) {
	cte, exists := qc.ctes[rel.Name]
	if exists {
		return &Table{Rel: rel, Columns: cte.Columns}, nil
	}
	src, err := qc.catalog.GetTable(rel)
	if err != nil {
		return nil, err
	}
	var cols []*Column
	for _, c := range src.Columns {
		cols = append(cols, ConvertColumn(rel, c))
	}
	return &Table{Rel: rel, Columns: cols}, nil
}

func (qc QueryCatalog) GetFunc(rel *ast.FuncName) (*Function, error) {
	funcs, err := qc.catalog.ListFuncsByName(rel)
	if err != nil {
		return nil, err
	}
	if len(funcs) == 0 {
		return nil, fmt.Errorf("function not found: %s", rel.Name)
	}
	return &Function{
		Rel:        rel,
		Outs:       funcs[0].OutArgs(),
		ReturnType: funcs[0].ReturnType,
	}, nil
}
