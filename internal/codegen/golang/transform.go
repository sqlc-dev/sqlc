package golang

import (
	"slices"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// transform applies the options that are changes to the generated code as a
// whole, rather than to one part of it, to a file with query methods.
func (g *generator) transform(f *goast.File) *goast.File {
	if g.Options.EmitMethodsWithDbArgument {
		f = dbArgument(f)
	}
	return f
}

// dbArgument makes the query methods, and their counterparts in the Querier
// interface, take the database as an argument after the context, instead of
// using the one in the Queries struct.
func dbArgument(f *goast.File) *goast.File {
	db := goast.NewParam("db", goast.Name("DBTX"))
	return goast.Rewrite(f, func(n goast.Node) goast.Node {
		switch n := n.(type) {
		case *goast.FuncDecl:
			if n.Recv != nil && goast.String(n.Recv.Type) == "*Queries" {
				n.Type.Params = slices.Insert(n.Type.Params, 1, db)
			}
		case *goast.Method:
			n.Type.Params = slices.Insert(n.Type.Params, 1, db)
		case *goast.SelectorExpr:
			if goast.String(n) == "q.db" {
				return goast.Name("db")
			}
		}
		return n
	}).(*goast.File)
}
