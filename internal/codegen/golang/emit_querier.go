package golang

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/metadata"
)

// querierFile builds the file with the Querier interface.
func (g *generator) querierFile(string) *goast.File {
	querier := &goast.InterfaceType{}
	for _, q := range g.Queries {
		if typ := g.methodType(q); typ != nil {
			querier.Methods = append(querier.Methods, &goast.Method{Doc: q.Comments, Name: q.MethodName, Type: typ})
		}
	}

	f := g.file(g.Options.Package, "")
	f.Decls = []goast.Decl{
		&goast.TypeDecl{Name: "Querier", Type: querier},
		goast.Var("_", goast.Name("Querier"), &goast.CallExpr{
			Fun:  &goast.ParenExpr{X: goast.Ptr(goast.Name("Queries"))},
			Args: goast.Names("nil"),
		}),
	}
	return g.transform(f)
}

// methodType is the signature of the query's method in the Querier interface,
// or nil if the interface leaves the method out.
func (g *generator) methodType(q Query) *goast.FuncType {
	switch q.Cmd {
	case metadata.CmdCopyFrom:
		if !g.SQLDriver.IsPGX() {
			return nil
		}
		return copyFromType(q)
	case metadata.CmdBatchExec, metadata.CmdBatchMany, metadata.CmdBatchOne:
		return batchType(q)
	}
	return g.queryType(q)
}
