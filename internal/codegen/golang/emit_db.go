package golang

import (
	"go/token"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// dbFile builds the file with the DBTX interface and the Queries struct.
func (g *generator) dbFile(string) *goast.File {
	f := g.file(g.Options.Package, "")
	f.Decls = append(f.Decls, g.dbtxInterface(), g.newFunc())
	if g.emitPrepared() {
		f.Decls = append(f.Decls,
			g.prepareFunc(),
			g.closeMethod(),
			preparedMethod("exec", "ExecContext", "sql.Result", "error"),
			preparedMethod("query", "QueryContext", "*sql.Rows", "error"),
			preparedMethod("queryRow", "QueryRowContext", "*sql.Row"),
		)
	}
	f.Decls = append(f.Decls, g.queriesStruct())
	if !g.Options.EmitMethodsWithDbArgument {
		f.Decls = append(f.Decls, g.withTxMethod())
	}
	return f
}

// emitPrepared reports whether queries go through prepared statements, which
// is only supported for database/sql.
func (g *generator) emitPrepared() bool {
	return g.Options.EmitPreparedQueries && !g.SQLDriver.IsPGX()
}

func (g *generator) dbtxInterface() goast.Decl {
	query := goast.Params("", "context.Context", "", "string", "", "...any")
	dbtx := &goast.InterfaceType{}
	add := func(name string, typ *goast.FuncType) {
		dbtx.Methods = append(dbtx.Methods, &goast.Method{Name: name, Type: typ})
	}
	if g.SQLDriver.IsPGX() {
		add("Exec", goast.Signature(query, "pgconn.CommandTag", "error"))
		add("Query", goast.Signature(query, "pgx.Rows", "error"))
		add("QueryRow", goast.Signature(query, "pgx.Row"))
		if g.UsesCopyFrom {
			add("CopyFrom", goast.Signature(goast.Params(
				"ctx", "context.Context",
				"tableName", "pgx.Identifier",
				"columnNames", "[]string",
				"rowSrc", "pgx.CopyFromSource",
			), "int64", "error"))
		}
		if g.UsesBatch {
			add("SendBatch", goast.Signature(goast.Params("", "context.Context", "", "*pgx.Batch"), "pgx.BatchResults"))
		}
	} else {
		add("ExecContext", goast.Signature(query, "sql.Result", "error"))
		add("PrepareContext", goast.Signature(goast.Params("", "context.Context", "", "string"), "*sql.Stmt", "error"))
		add("QueryContext", goast.Signature(query, "*sql.Rows", "error"))
		add("QueryRowContext", goast.Signature(query, "*sql.Row"))
	}
	return &goast.TypeDecl{Name: "DBTX", Type: dbtx}
}

func (g *generator) newFunc() goast.Decl {
	var params []*goast.Param
	queries := &goast.CompositeLit{Type: goast.Name("Queries")}
	if !g.Options.EmitMethodsWithDbArgument {
		params = goast.Params("db", "DBTX")
		queries.Elts = []goast.Expr{keyValue("db", goast.Name("db"))}
	}
	return &goast.FuncDecl{
		Name: "New",
		Type: goast.Signature(params, "*Queries"),
		Body: []goast.Stmt{goast.Return(goast.Addr(queries))},
	}
}

func (g *generator) queriesStruct() goast.Decl {
	queries := &goast.StructType{}
	add := func(name, typ string) {
		queries.Fields = append(queries.Fields, &goast.Field{Name: name, Type: goast.Type(typ)})
	}
	if !g.Options.EmitMethodsWithDbArgument {
		add("db", "DBTX")
	}
	if g.emitPrepared() {
		add("tx", "*sql.Tx")
		for _, q := range g.Queries {
			add(q.FieldName, "*sql.Stmt")
		}
	}
	return &goast.TypeDecl{Name: "Queries", Type: queries}
}

func (g *generator) withTxMethod() goast.Decl {
	tx := "*sql.Tx"
	if g.SQLDriver.IsPGX() {
		tx = "pgx.Tx"
	}
	queries := &goast.CompositeLit{
		Type:      goast.Name("Queries"),
		Elts:      []goast.Expr{keyValue("db", goast.Name("tx"))},
		Multiline: true,
	}
	if g.emitPrepared() {
		queries.Elts = append(queries.Elts, keyValue("tx", goast.Name("tx")))
		for _, q := range g.Queries {
			queries.Elts = append(queries.Elts, keyValue(q.FieldName, preparedStmt(q)))
		}
	}
	return queriesMethod(nil, "WithTx", goast.Signature(goast.Params("tx", tx), "*Queries"),
		goast.Return(goast.Addr(queries)),
	)
}

// prepareFunc builds Prepare, which prepares every query's statement.
func (g *generator) prepareFunc() goast.Decl {
	body := []goast.Stmt{
		goast.Define("q", &goast.CompositeLit{
			Type: goast.Name("Queries"),
			Elts: []goast.Expr{keyValue("db", goast.Name("db"))},
		}),
		goast.Var("err", goast.Name("error"), nil),
	}
	if len(g.Queries) == 0 {
		body = append(body, goast.Assign("_", goast.Name("err")))
	}
	for _, q := range g.Queries {
		prepare := ifErr(goast.Name("nil"), errorf("error preparing query "+q.MethodName+": %w", "err"))
		prepare.Init = &goast.AssignStmt{
			Lhs: []goast.Expr{preparedStmt(q), goast.Name("err")},
			Tok: token.ASSIGN,
			Rhs: []goast.Expr{goast.Call("db.PrepareContext", goast.Name("ctx"), goast.NewIdent(q.ConstantName))},
		}
		body = append(body, prepare)
	}
	body = append(body, goast.Return(goast.Addr(goast.Name("q")), goast.Name("nil")))
	return &goast.FuncDecl{
		Name: "Prepare",
		Type: goast.Signature(ctxParams(goast.Params("db", "DBTX")...), "*Queries", "error"),
		Body: body,
	}
}

// closeMethod builds Close, which closes every query's statement.
func (g *generator) closeMethod() goast.Decl {
	body := []goast.Stmt{goast.Var("err", goast.Name("error"), nil)}
	for _, q := range g.Queries {
		body = append(body, goast.If(notNil(preparedStmt(q)), &goast.IfStmt{
			Init: goast.Define("cerr", goast.CallMethod(preparedStmt(q), "Close")),
			Cond: notNil(goast.Name("cerr")),
			Body: []goast.Stmt{goast.Assign("err", errorf("error closing "+q.FieldName+": %w", "cerr"))},
		}))
	}
	body = append(body, goast.Return(goast.Name("err")))
	return queriesMethod(nil, "Close", goast.Signature(nil, "error"), body...)
}

// preparedMethod builds a method that runs a query with the method of the
// same purpose in database/sql: on the prepared statement if there is one, in
// the transaction if there is one, and on the database otherwise.
func preparedMethod(name, method string, results ...string) goast.Decl {
	run := func(on goast.Expr, args ...string) []goast.Stmt {
		call := goast.CallMethod(on, method, goast.Names(args...)...)
		call.Ellipsis = true
		return []goast.Stmt{goast.Return(call)}
	}
	params := ctxParams(goast.Params("stmt", "*sql.Stmt", "query", "string", "args", "...any")...)
	return queriesMethod(nil, name, goast.Signature(params, results...), &goast.SwitchStmt{
		Cases: []*goast.CaseClause{
			{
				List: []goast.Expr{goast.Binary(notNil(goast.Name("stmt")), token.LAND, notNil(goast.Name("q.tx")))},
				Body: run(goast.Call("q.tx.StmtContext", goast.Names("ctx", "stmt")...), "ctx", "args"),
			},
			{
				List: []goast.Expr{notNil(goast.Name("stmt"))},
				Body: run(goast.Name("stmt"), "ctx", "args"),
			},
			{
				Default: true,
				Body:    run(goast.Name("q.db"), "ctx", "query", "args"),
			},
		},
	})
}

// preparedStmt is the field of the Queries struct with the query's statement.
func preparedStmt(q Query) goast.Expr {
	return goast.Select(goast.Name("q"), q.FieldName)
}

func keyValue(key string, value goast.Expr) goast.Expr {
	return &goast.KeyValueExpr{Key: goast.NewIdent(key), Value: value}
}

// errorf wraps the error in the variable err.
func errorf(format, err string) goast.Expr {
	return goast.Call("fmt.Errorf", goast.Str(format), goast.Name(err))
}
