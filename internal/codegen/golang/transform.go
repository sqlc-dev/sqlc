package golang

import (
	"slices"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// transform applies the options that are changes to the generated code as a
// whole, rather than to one part of it, to a file with query methods.
func (g *generator) transform(f *goast.File) {
	if g.Options.EmitMethodsWithDbArgument {
		dbArgument(f)
	}
}

// dbArgument makes the query methods take the database as an argument after
// the context, instead of using the one in the Queries struct.
func dbArgument(f *goast.File) {
	addParam := func(typ *goast.FuncType) {
		typ.Params = slices.Insert(typ.Params, 1, goast.NewParam("db", "DBTX"))
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *goast.FuncDecl:
			if isQueriesMethod(d) {
				addParam(d.Type)
				goast.Rewrite(d, useDBArgument)
			}
		case *goast.TypeDecl:
			if querier, ok := d.Type.(*goast.InterfaceType); ok {
				for _, method := range querier.Methods {
					addParam(method.Type)
				}
			}
		}
	}
}

// useDBArgument replaces q.db with db.
func useDBArgument(n goast.Node) goast.Node {
	if sel, ok := n.(*goast.SelectorExpr); ok && sel.Sel == "db" {
		if x, ok := sel.X.(*goast.Ident); ok && x.Name == "q" {
			return goast.Name("db")
		}
	}
	return n
}

func isQueriesMethod(d *goast.FuncDecl) bool {
	if d.Recv == nil {
		return false
	}
	ptr, ok := d.Recv.Type.(*goast.StarExpr)
	if !ok {
		return false
	}
	name, ok := ptr.X.(*goast.Ident)
	return ok && name.Name == "Queries"
}
