package golang

import (
	"go/token"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/metadata"
)

// queryFile builds the file with the queries from one source file. The code
// that runs :copyfrom and :batch* queries is in files of its own.
func (g *generator) queryFile(source string) *goast.File {
	f := g.file(g.Options.Package, source)
	for _, q := range g.Queries {
		if q.SourceName != source || isBatch(q) {
			continue
		}
		if !isCopyFrom(q) || !g.SQLDriver.IsPGX() {
			f.Decls = append(f.Decls, sqlConst(q))
		}
		if q.Arg.EmitStruct() {
			fields := q.Arg.Struct.Fields
			if !g.SQLDriver.IsPGX() {
				fields = q.Arg.UniqueFields()
			}
			f.Decls = append(f.Decls, structDecl(q.Arg.Struct.Name, fields))
		}
		if q.Ret.EmitStruct() {
			f.Decls = append(f.Decls, structDecl(q.Ret.Struct.Name, q.Ret.Struct.Fields))
		}
		if typ := g.queryType(q); typ != nil {
			f.Decls = append(f.Decls, queriesMethod(q.Comments, q.MethodName, typ, g.queryBody(q)...))
		}
	}
	return g.transform(f)
}

// queryType is the signature of the method that runs the query, or nil if the
// query's command doesn't have one with this driver.
func (g *generator) queryType(q Query) *goast.FuncType {
	var results []goast.Expr
	switch q.Cmd {
	case metadata.CmdOne:
		results = []goast.Expr{q.Ret.DefineType(), goast.Name("error")}
	case metadata.CmdMany:
		results = []goast.Expr{goast.SliceOf(q.Ret.DefineType()), goast.Name("error")}
	case metadata.CmdExec:
		results = goast.Names("error")
	case metadata.CmdExecRows:
		results = goast.Names("int64", "error")
	case metadata.CmdExecLastId:
		if g.SQLDriver.IsPGX() {
			return nil
		}
		results = goast.Names("int64", "error")
	case metadata.CmdExecResult:
		if g.SQLDriver.IsPGX() {
			results = goast.Names("pgconn.CommandTag", "error")
		} else {
			results = goast.Names("sql.Result", "error")
		}
	default:
		return nil
	}
	return &goast.FuncType{Params: ctxParams(q.Arg.methodParams()...), Results: results}
}

func (g *generator) queryBody(q Query) []goast.Stmt {
	body, call := g.runQuery(q)
	switch q.Cmd {
	case metadata.CmdOne:
		return append(body, g.oneBody(q, call)...)
	case metadata.CmdMany:
		return append(body, g.manyBody(q, call)...)
	case metadata.CmdExec:
		return append(body, g.execBody(q, call)...)
	case metadata.CmdExecRows:
		return append(body, g.execRowsBody(q, call)...)
	case metadata.CmdExecLastId:
		return append(body,
			goast.Define("result, err", call),
			ifErr(goast.Int(0), g.wrapErr(q)),
			goast.Return(goast.Call("result.LastInsertId")),
		)
	case metadata.CmdExecResult:
		return append(body, g.execResultBody(q, call)...)
	}
	return nil
}

func (g *generator) oneBody(q Query, call goast.Expr) []goast.Stmt {
	body := []goast.Stmt{goast.Define("row", call)}
	if q.Arg.isEmpty() || q.Arg.Pair() != q.Ret.Pair() || !goast.Equal(q.Arg.DefineType(), q.Ret.DefineType()) {
		body = append(body, goast.Var(q.Ret.Name, q.Ret.Type(), nil))
	}
	body = append(body, goast.Define("err", scan("row", q)))
	if g.Options.WrapErrors {
		body = append(body, g.rewrapErr(q))
	}
	return append(body, goast.Return(q.Ret.ReturnName(), goast.Name("err")))
}

func (g *generator) manyBody(q Query, call goast.Expr) []goast.Stmt {
	fail := func() []goast.Expr { return []goast.Expr{goast.Name("nil"), g.wrapErr(q)} }
	body := []goast.Stmt{
		goast.Define("rows, err", call),
		ifErr(fail()...),
		&goast.DeferStmt{Call: goast.Call("rows.Close")},
		g.newItems(q),
		&goast.ForStmt{Cond: goast.Call("rows.Next"), Body: []goast.Stmt{
			goast.Var(q.Ret.Name, q.Ret.Type(), nil),
			ifErrFrom(scan("rows", q), fail()...),
			goast.Assign("items", goast.Call("append", goast.Name("items"), q.Ret.ReturnName())),
		}},
	}
	if !g.SQLDriver.IsPGX() {
		body = append(body, ifErrFrom(goast.Call("rows.Close"), fail()...))
	}
	return append(body,
		ifErrFrom(goast.Call("rows.Err"), fail()...),
		goast.Return(goast.Names("items", "nil")...),
	)
}

func (g *generator) execBody(q Query, call goast.Expr) []goast.Stmt {
	body := []goast.Stmt{goast.Define("_, err", call)}
	switch {
	case g.Options.WrapErrors && g.SQLDriver.IsPGX():
		return append(body, ifErr(g.wrapErr(q)), goast.Return(goast.Name("nil")))
	case g.Options.WrapErrors:
		body = append(body, g.rewrapErr(q))
	}
	return append(body, goast.Return(goast.Name("err")))
}

func (g *generator) execRowsBody(q Query, call goast.Expr) []goast.Stmt {
	results := []goast.Expr{goast.Call(q.ExecResultName + ".RowsAffected")}
	if g.SQLDriver.IsPGX() {
		results = append(results, goast.Name("nil"))
	}
	return []goast.Stmt{
		goast.Define(q.ExecResultName+", err", call),
		ifErr(goast.Int(0), g.wrapErr(q)),
		goast.Return(results...),
	}
}

func (g *generator) execResultBody(q Query, call goast.Expr) []goast.Stmt {
	if !g.Options.WrapErrors {
		return []goast.Stmt{goast.Return(call)}
	}
	return []goast.Stmt{
		goast.Define("result, err", call),
		g.rewrapErr(q),
		goast.Return(goast.Names("result", "err")...),
	}
}

// wrapErr is err, wrapped with the query's name if the options ask for that.
func (g *generator) wrapErr(q Query) goast.Expr {
	if !g.Options.WrapErrors {
		return goast.Name("err")
	}
	return errorf("query "+q.MethodName+": %w", "err")
}

// rewrapErr replaces err with the wrapped error if it isn't nil.
func (g *generator) rewrapErr(q Query) goast.Stmt {
	return goast.If(notNil(goast.Name("err")), goast.Assign("err", g.wrapErr(q)))
}

// runQuery is the call that runs the query, and the statements that have to
// come before it.
func (g *generator) runQuery(q Query) ([]goast.Stmt, goast.Expr) {
	if !g.SQLDriver.IsPGX() && q.Arg.HasSqlcSlices() {
		args := goast.Names("ctx", "query", "queryParams")
		if g.emitPrepared() {
			// The query's text depends on the length of the slices, so
			// there is no statement to run it with.
			args = goast.Names("ctx", "nil", "query", "queryParams")
		}
		call := goast.Call(g.runMethod(q), args...)
		call.Ellipsis = true
		return expandSlices(q), call
	}

	args := []goast.Expr{goast.Name("ctx"), goast.NewIdent(q.ConstantName)}
	if g.emitPrepared() {
		args = []goast.Expr{goast.Name("ctx"), preparedStmt(q), goast.NewIdent(q.ConstantName)}
	}
	params := q.Arg.Params()
	return nil, hang(goast.Call(g.runMethod(q), append(args, params...)...), len(params))
}

// runMethod is the name of the method that runs the query.
func (g *generator) runMethod(q Query) string {
	pgx, std, prepared := "q.db.Exec", "q.db.ExecContext", "q.exec"
	switch q.Cmd {
	case metadata.CmdOne:
		pgx, std, prepared = "q.db.QueryRow", "q.db.QueryRowContext", "q.queryRow"
	case metadata.CmdMany:
		pgx, std, prepared = "q.db.Query", "q.db.QueryContext", "q.query"
	}
	switch {
	case g.SQLDriver.IsPGX():
		return pgx
	case g.emitPrepared():
		return prepared
	}
	return std
}

// expandSlices replaces the placeholder of each sqlc.slice() argument in the
// query with one placeholder per element, and collects the arguments to match.
func expandSlices(q Query) []goast.Stmt {
	body := []goast.Stmt{
		goast.Define("query", goast.NewIdent(q.ConstantName)),
		goast.Var("queryParams", goast.Type("[]any"), nil),
	}
	if q.Arg.Struct == nil {
		// A single argument isn't packed in a struct. It has to be a slice,
		// since the query has one.
		return append(body, expandSlice(goast.NewIdent(q.Arg.Name), q.Arg.Column.Name))
	}
	for _, f := range q.Arg.Struct.Fields {
		arg := q.Arg.VariableForField(f)
		if f.HasSqlcSlice() {
			body = append(body, expandSlice(arg, f.Column.Name))
		} else {
			body = append(body, appendParam(arg))
		}
	}
	return body
}

func expandSlice(arg goast.Expr, column string) goast.Stmt {
	length := goast.Call("len", arg)
	replace := func(with goast.Expr) goast.Stmt {
		return goast.Assign("query", goast.Call("strings.Replace",
			goast.Name("query"), verbatim("/*SLICE:"+column+"*/?"), with, goast.Int(1)))
	}
	return &goast.IfStmt{
		Cond: goast.Binary(length, token.GTR, goast.Int(0)),
		Body: []goast.Stmt{
			&goast.RangeStmt{Key: "_", Value: "v", X: arg, Body: []goast.Stmt{appendParam(goast.Name("v"))}},
			replace(&goast.SliceExpr{
				X:   goast.Call("strings.Repeat", goast.Str(",?"), length),
				Low: goast.Int(1),
			}),
		},
		Else: []goast.Stmt{replace(goast.Str("NULL"))},
	}
}

func appendParam(arg goast.Expr) goast.Stmt {
	return goast.Assign("queryParams", goast.Call("append", goast.Name("queryParams"), arg))
}
