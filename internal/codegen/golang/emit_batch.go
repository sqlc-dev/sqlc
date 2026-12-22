package golang

import (
	"go/token"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/metadata"
)

// batchFile builds the file with the :batch* queries, which only pgx supports.
func (g *generator) batchFile(name string) *goast.File {
	f := g.file(g.Options.Package, name)
	f.Decls = append(f.Decls, &goast.ValueDecl{
		Tok:     token.VAR,
		Grouped: true,
		Specs: []*goast.ValueSpec{{
			Name:  "ErrBatchAlreadyClosed",
			Value: goast.Call("errors.New", goast.Str("batch already closed")),
		}},
	})
	for _, q := range g.Queries {
		if isBatch(q) {
			f.Decls = append(f.Decls, g.batchDecls(q)...)
		}
	}
	return g.transform(f)
}

func batchType(q Query) *goast.FuncType {
	return &goast.FuncType{
		Params:  ctxParams(q.Arg.sliceParams()...),
		Results: []goast.Expr{goast.Ptr(goast.NewIdent(batchResults(q)))},
	}
}

// batchResults is the name of the type the query's method returns.
func batchResults(q Query) string {
	return q.MethodName + "BatchResults"
}

func (g *generator) batchDecls(q Query) []goast.Decl {
	decls := []goast.Decl{
		sqlConst(q),
		&goast.TypeDecl{Name: batchResults(q), Type: &goast.StructType{Fields: []*goast.Field{
			{Name: "br", Type: goast.Name("pgx.BatchResults")},
			{Name: "tot", Type: goast.Name("int")},
			{Name: "closed", Type: goast.Name("bool")},
		}}},
	}
	if q.Arg.Struct != nil {
		decls = append(decls, structDecl(q.Arg.Struct.Name, q.Arg.Struct.Fields))
	}
	if q.Ret.EmitStruct() {
		decls = append(decls, structDecl(q.Ret.Struct.Name, q.Ret.Struct.Fields))
	}
	decls = append(decls, sendBatch(q))
	switch q.Cmd {
	case metadata.CmdBatchExec:
		decls = append(decls, batchExec(q))
	case metadata.CmdBatchMany:
		decls = append(decls, g.batchQuery(q))
	case metadata.CmdBatchOne:
		decls = append(decls, batchQueryRow(q))
	}
	return append(decls, batchMethod(q, "Close", goast.Signature(nil, "error"),
		goast.Assign("b.closed", goast.Name("true")),
		goast.Return(goast.Call("b.br.Close")),
	))
}

// sendBatch builds the query's method, which queues the query once for each
// argument.
func sendBatch(q Query) goast.Decl {
	queue := goast.Call("batch.Queue", goast.NewIdent(q.ConstantName), goast.Name("vals"))
	queue.Ellipsis = true
	return queriesMethod(q.Comments, q.MethodName, batchType(q),
		goast.Define("batch", goast.Addr(&goast.CompositeLit{Type: goast.Name("pgx.Batch")})),
		&goast.RangeStmt{Key: "_", Value: "a", X: goast.NewIdent(q.Arg.Name), Body: []goast.Stmt{
			goast.Define("vals", rowValues(q, goast.Name("a"))),
			&goast.ExprStmt{X: queue},
		}},
		goast.Define("br", goast.Call("q.db.SendBatch", goast.Names("ctx", "batch")...)),
		goast.Return(goast.Addr(&goast.CompositeLit{
			Type: goast.NewIdent(batchResults(q)),
			Elts: []goast.Expr{
				goast.Name("br"),
				goast.Call("len", goast.NewIdent(q.Arg.Name)),
				goast.Name("false"),
			},
		})),
	)
}

func batchMethod(q Query, name string, typ *goast.FuncType, body ...goast.Stmt) goast.Decl {
	return &goast.FuncDecl{
		Recv: goast.NewParam("b", goast.Ptr(goast.NewIdent(batchResults(q)))),
		Name: name,
		Type: typ,
		Body: body,
	}
}

// batchLoop builds a method that reads the results of a batch in order and
// passes each one to f, a callback that takes the result's index, the values
// read from it and an error. The loop runs body for each result.
func batchLoop(q Query, name string, values []goast.Expr, body ...goast.Stmt) goast.Decl {
	callback := &goast.FuncType{Params: goast.Params("", "int")}
	for _, typ := range values {
		callback.Params = append(callback.Params, goast.NewParam("", typ))
	}
	callback.Params = append(callback.Params, goast.Params("", "error")...)
	return batchMethod(q, name, goast.Signature([]*goast.Param{goast.NewParam("f", callback)}),
		&goast.DeferStmt{Call: goast.Call("b.br.Close")},
		&goast.ForStmt{
			Init: goast.Define("t", goast.Int(0)),
			Cond: goast.Binary(goast.Name("t"), token.LSS, goast.Name("b.tot")),
			Post: &goast.IncDecStmt{X: goast.Name("t"), Tok: token.INC},
			Body: body,
		},
	)
}

// callBack calls the callback, which may be nil, with the result's index and
// args.
func callBack(args ...goast.Expr) goast.Stmt {
	return goast.If(notNil(goast.Name("f")),
		&goast.ExprStmt{X: goast.Call("f", append(goast.Names("t"), args...)...)},
	)
}

// skipClosed goes on to the next result if the batch is closed, after passing
// args to the callback with the error that says so.
func skipClosed(args ...goast.Expr) goast.Stmt {
	return goast.If(goast.Name("b.closed"),
		callBack(append(args, goast.Name("ErrBatchAlreadyClosed"))...),
		&goast.ContinueStmt{},
	)
}

func batchExec(q Query) goast.Decl {
	return batchLoop(q, "Exec", nil,
		skipClosed(),
		goast.Define("_, err", goast.Call("b.br.Exec")),
		callBack(goast.Name("err")),
	)
}

func (g *generator) batchQuery(q Query) goast.Decl {
	readRows := &goast.FuncLit{Type: goast.Signature(nil, "error"), Body: []goast.Stmt{
		goast.Define("rows, err", goast.Call("b.br.Query")),
		ifErr(goast.Name("err")),
		&goast.DeferStmt{Call: goast.Call("rows.Close")},
		&goast.ForStmt{Cond: goast.Call("rows.Next"), Body: []goast.Stmt{
			goast.Var(q.Ret.Name, q.Ret.Type(), nil),
			ifErrFrom(scan("rows", q), goast.Name("err")),
			goast.Assign("items", goast.Call("append", goast.Name("items"), q.Ret.ReturnName())),
		}},
		goast.Return(goast.Call("rows.Err")),
	}}
	return batchLoop(q, "Query", []goast.Expr{goast.SliceOf(q.Ret.DefineType())},
		g.newItems(q),
		skipClosed(goast.Name("items")),
		goast.Define("err", &goast.CallExpr{Fun: readRows}),
		callBack(goast.Names("items", "err")...),
	)
}

func batchQueryRow(q Query) goast.Decl {
	var zero goast.Expr = goast.NewIdent(q.Ret.Name)
	if q.Ret.IsPointer() {
		zero = goast.Name("nil")
	}
	return batchLoop(q, "QueryRow", []goast.Expr{q.Ret.DefineType()},
		goast.Var(q.Ret.Name, q.Ret.Type(), nil),
		skipClosed(zero),
		goast.Define("row", goast.Call("b.br.QueryRow")),
		goast.Define("err", scan("row", q)),
		callBack(q.Ret.ReturnName(), goast.Name("err")),
	)
}
