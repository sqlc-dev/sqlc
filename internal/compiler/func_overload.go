package compiler

import (
	"strings"

	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

// resolveFuncCall picks the overload of a function call that sqlc types the
// call with. The catalog lists the overloads that take the call's number of
// arguments in catalog order, and the first is used unless it cannot take an
// argument whose type argType knows: string_agg(bytea, bytea) comes first but
// cannot take a text column, so string_agg(title, ',') is
// string_agg(text, text).
func (c *Compiler) resolveFuncCall(cat *catalog.Catalog, call *ast.FuncCall, argType func(ast.Node) string) (*catalog.Function, error) {
	funs, err := cat.ResolveFuncCallCandidates(call)
	if err != nil {
		return nil, err
	}
	if len(funs) == 1 || c.conf.Engine != config.EnginePostgreSQL || call.Args == nil {
		return &funs[0], nil
	}
	argTypes := make([]string, len(call.Args.Items))
	for i, arg := range call.Args.Items {
		argTypes[i] = argType(arg)
	}
	for i := range funs {
		if pgAcceptsArgs(funs[i].InArgs(), argTypes) {
			return &funs[i], nil
		}
	}
	return &funs[0], nil
}

// outputArgType is the type of a function argument in a statement's output
// that names a column of tables or is cast, and "" for anything else.
func outputArgType(tables, rtables []*Table) func(ast.Node) string {
	return func(arg ast.Node) string {
		ref, ok := arg.(*ast.ColumnRef)
		if !ok {
			return castArgType(arg)
		}
		cols, err := outputColumnRefs(&ast.ResTarget{}, tablesForRef(ref, tables, rtables), ref)
		if err != nil || len(cols) != 1 || cols[0].IsArray {
			return ""
		}
		return pgCanonicalType(cols[0].DataType)
	}
}

// castArgType is the type an argument is cast to, or "".
func castArgType(arg ast.Node) string {
	cast, ok := arg.(*ast.TypeCast)
	if !ok || cast.TypeName == nil {
		return ""
	}
	col := toColumn(cast.TypeName)
	if col.IsArray {
		return ""
	}
	return pgCanonicalType(col.DataType)
}

// pgAcceptsArgs reports whether parameters can take arguments of the given
// types. An argument or parameter of unknown or polymorphic type fits, and a
// text parameter takes any string type, as PostgreSQL casts them to text
// implicitly.
func pgAcceptsArgs(params []*catalog.Argument, argTypes []string) bool {
	for i, arg := range argTypes {
		if arg == "" || i >= len(params) || params[i].Type == nil {
			continue
		}
		param := pgCanonicalType(params[i].Type.Name)
		if param == "" || param == arg {
			continue
		}
		if param == "text" && pgStringTypes[arg] {
			continue
		}
		return false
	}
	return true
}

var pgStringTypes = map[string]bool{
	"text":              true,
	"character varying": true,
	"character":         true,
	"name":              true,
}

// pgCanonicalType spells a PostgreSQL type the way the catalog's function
// signatures do, or returns "" for a type it does not know, which then fits
// any parameter.
func pgCanonicalType(name string) string {
	name = strings.TrimPrefix(name, "pg_catalog.")
	switch name {
	case "int2", "smallint":
		return "smallint"
	case "int", "int4", "integer":
		return "integer"
	case "int8", "bigint":
		return "bigint"
	case "float4", "real":
		return "real"
	case "float8", "double precision":
		return "double precision"
	case "numeric", "decimal":
		return "numeric"
	case "bool", "boolean":
		return "boolean"
	case "varchar", "character varying":
		return "character varying"
	case "bpchar", "char", "character":
		return "character"
	case "timestamptz", "timestamp with time zone":
		return "timestamp with time zone"
	case "timestamp", "timestamp without time zone":
		return "timestamp without time zone"
	case "timetz", "time with time zone":
		return "time with time zone"
	case "time", "time without time zone":
		return "time without time zone"
	case "text", "bytea", "name", "date", "interval", "json", "jsonb", "uuid":
		return name
	}
	return ""
}
