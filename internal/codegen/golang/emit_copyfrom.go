package golang

import (
	"go/token"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// copyfromFile builds the file with the :copyfrom queries.
func (g *generator) copyfromFile(name string) *goast.File {
	f := g.file(g.Options.Package, name)
	for _, q := range g.Queries {
		if !isCopyFrom(q) {
			continue
		}
		if g.SQLDriver.IsPGX() {
			f.Decls = append(f.Decls, pgxCopyFrom(q)...)
		} else {
			f.Decls = append(f.Decls, mysqlCopyFrom(q)...)
		}
	}
	return g.transform(f)
}

func copyFromType(q Query) *goast.FuncType {
	return goast.Signature(ctxParams(q.Arg.sliceParams()...), "int64", "error")
}

// pgxCopyFrom builds the query's method along with the pgx.CopyFromSource it
// passes to CopyFrom.
func pgxCopyFrom(q Query) []goast.Decl {
	iterator := "iteratorFor" + q.MethodName
	method := func(recv goast.Expr, name string, typ *goast.FuncType, body ...goast.Stmt) goast.Decl {
		return &goast.FuncDecl{Recv: goast.NewParam("r", recv), Name: name, Type: typ, Body: body}
	}
	firstRow := &goast.IndexExpr{X: goast.Name("r.rows"), Indices: []goast.Expr{goast.Int(0)}}
	restRows := &goast.SliceExpr{X: goast.Name("r.rows"), Low: goast.Int(1)}
	rowCount := goast.Call("len", goast.Name("r.rows"))

	return []goast.Decl{
		&goast.TypeDecl{
			Doc:  goast.Comment(iterator + " implements pgx.CopyFromSource."),
			Name: iterator,
			Type: &goast.StructType{Fields: []*goast.Field{
				{Name: "rows", Type: goast.SliceOf(q.Arg.DefineType())},
				{Name: "skippedFirstNextCall", Type: goast.Name("bool")},
			}},
		},
		method(goast.Ptr(goast.NewIdent(iterator)), "Next", goast.Signature(nil, "bool"),
			goast.If(goast.Binary(rowCount, token.EQL, goast.Int(0)),
				goast.Return(goast.Name("false")),
			),
			goast.If(goast.Not(goast.Name("r.skippedFirstNextCall")),
				goast.Assign("r.skippedFirstNextCall", goast.Name("true")),
				goast.Return(goast.Name("true")),
			),
			goast.Assign("r.rows", restRows),
			goast.Return(goast.Binary(rowCount, token.GTR, goast.Int(0))),
		),
		method(goast.NewIdent(iterator), "Values", goast.Signature(nil, "[]any", "error"),
			goast.Return(rowValues(q, firstRow), goast.Name("nil")),
		),
		method(goast.NewIdent(iterator), "Err", goast.Signature(nil, "error"),
			goast.Return(goast.Name("nil")),
		),
		queriesMethod(q.Comments, q.MethodName, copyFromType(q),
			goast.Return(goast.Call("q.db.CopyFrom",
				goast.Name("ctx"),
				q.TableIdentifierAsGoSlice(),
				q.Arg.ColumnNamesAsGoSlice(),
				goast.Addr(&goast.CompositeLit{
					Type: goast.NewIdent(iterator),
					Elts: []goast.Expr{keyValue("rows", goast.NewIdent(q.Arg.Name))},
				}),
			)),
		),
	}
}

// rowValues is the []any with the values of a row, one element of the slice
// that the query's method takes.
func rowValues(q Query, row goast.Expr) goast.Expr {
	values := &goast.CompositeLit{Type: goast.Type("[]any"), Multiline: true}
	if q.Arg.Struct == nil {
		values.Elts = []goast.Expr{row}
		return values
	}
	for _, f := range q.Arg.Struct.Fields {
		values.Elts = append(values.Elts, goast.Select(row, f.Name))
	}
	return values
}

const loadDataDoc = ` uses MySQL's LOAD DATA LOCAL INFILE and is not atomic.

Errors and duplicate keys are treated as warnings and insertion will
continue, even without an error for some cases.  Use this in a transaction
and use SHOW WARNINGS to check for any problems and roll back if you want to.

Check the documentation for more information:
https://dev.mysql.com/doc/refman/8.0/en/load-data.html#load-data-error-handling`

// mysqlCopyFrom builds the query's method, which loads the rows with LOAD DATA
// LOCAL INFILE, along with the function that writes them as TSV.
func mysqlCopyFrom(q Query) []goast.Decl {
	var (
		sequence = "readerHandlerSequenceFor" + q.MethodName
		convert  = "convertRowsFor" + q.MethodName
		fields   = q.Arg.CopyFromMySQLFields()
	)

	var appends []goast.Stmt
	for _, f := range fields {
		method := "e.AppendValue"
		switch goast.String(f.Type) {
		case "string":
			method = "e.AppendString"
		case "[]byte", "json.RawMessage":
			method = "e.AppendBytes"
		}
		value := goast.Name("row")
		if q.Arg.Struct != nil {
			value = goast.Select(value, f.Name)
		}
		appends = append(appends, &goast.ExprStmt{X: goast.Call(method, value)})
	}

	var columns []string
	for _, name := range q.Arg.ColumnNames() {
		columns = append(columns, quoteMySQLIdent(name))
	}
	// The statement is a format string, so a % in a name has to be doubled.
	literal := func(s string) string { return strings.ReplaceAll(s, "%", "%%") }
	load := "LOAD DATA LOCAL INFILE '%s' INTO TABLE " + literal(q.TableIdentifierForMySQL()) +
		" %s (" + literal(strings.Join(columns, ", ")) + ")"

	return []goast.Decl{
		goast.Var(sequence, goast.Name("uint32"), goast.Int(1)),
		&goast.FuncDecl{
			Name: convert,
			Type: goast.Signature(append(goast.Params("w", "*io.PipeWriter"), q.Arg.sliceParams()...)),
			Body: []goast.Stmt{
				goast.Define("e", goast.Call("mysqltsv.NewEncoder",
					goast.Name("w"), goast.Int(len(fields)), goast.Name("nil"))),
				&goast.RangeStmt{Key: "_", Value: "row", X: goast.NewIdent(q.Arg.Name), Body: appends},
				&goast.ExprStmt{X: goast.Call("w.CloseWithError", goast.Call("e.Close"))},
			},
		},
		queriesMethod(
			append(append(goast.Doc{}, q.Comments...), goast.Comment(q.MethodName+loadDataDoc)...),
			q.MethodName, copyFromType(q),
			goast.Define("pr, pw", goast.Call("io.Pipe")),
			&goast.DeferStmt{Call: goast.Call("pr.Close")},
			goast.Define("rh", goast.Call("fmt.Sprintf",
				goast.Str(q.MethodName+"_%d"),
				goast.Call("atomic.AddUint32", goast.Addr(goast.NewIdent(sequence)), goast.Int(1)),
			)),
			&goast.ExprStmt{X: goast.Call("mysql.RegisterReaderHandler", goast.Name("rh"), &goast.FuncLit{
				Type:    goast.Signature(nil, "io.Reader"),
				Body:    []goast.Stmt{goast.Return(goast.Name("pr"))},
				OneLine: true,
			})},
			&goast.DeferStmt{Call: goast.Call("mysql.DeregisterReaderHandler", goast.Name("rh"))},
			&goast.GoStmt{Call: &goast.CallExpr{
				Fun:  goast.NewIdent(convert),
				Args: []goast.Expr{goast.Name("pw"), goast.NewIdent(q.Arg.Name)},
			}},
			&goast.CommentStmt{Doc: goast.Comment(
				"The string interpolation is necessary because LOAD DATA INFILE requires\n" +
					"the file name to be given as a literal string.")},
			goast.Define("result, err", goast.Call("q.db.ExecContext",
				goast.Name("ctx"),
				goast.Call("fmt.Sprintf",
					goast.Str(load),
					goast.Binary(goast.Str("Reader::"), token.ADD, goast.Name("rh")),
					goast.Name("mysqltsv.Escaping"),
				),
			)),
			ifErr(goast.Int(0), goast.Name("err")),
			goast.Return(goast.Call("result.RowsAffected")),
		),
	}
}
