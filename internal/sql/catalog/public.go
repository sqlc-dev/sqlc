package catalog

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

func (c *Catalog) schemasToSearch(ns string) []string {
	if ns == "" {
		ns = c.DefaultSchema
	}
	return append(c.SearchPath, ns)
}

func (c *Catalog) ListFuncsByName(rel *ast.FuncName) ([]Function, error) {
	var funcs []Function
	lowered := strings.ToLower(rel.Name)
	for _, ns := range c.schemasToSearch(rel.Schema) {
		s, err := c.getSchema(ns)
		if err != nil {
			return nil, err
		}
		for i := range s.Funcs {
			if strings.ToLower(s.Funcs[i].Name) == lowered {
				funcs = append(funcs, *s.Funcs[i])
			}
		}
	}
	return funcs, nil
}

func (c *Catalog) ResolveFuncCall(call *ast.FuncCall) (*Function, error) {
	// Do not validate unknown functions
	funs, err := c.ListFuncsByName(call.Func)
	if err != nil || len(funs) == 0 {
		return nil, sqlerr.FunctionNotFound(call.Func.Name)
	}

	// https://www.postgresql.org/docs/current/sql-syntax-calling-funcs.html
	var positional []ast.Node
	var named []*ast.NamedArgExpr

	if call.Args != nil {
		for _, arg := range call.Args.Items {
			if narg, ok := arg.(*ast.NamedArgExpr); ok {
				named = append(named, narg)
			} else {
				// The mixed notation combines positional and named notation.
				// However, as already mentioned, named arguments cannot precede
				// positional arguments.
				if len(named) > 0 {
					return nil, &sqlerr.Error{
						Code:     "",
						Message:  "positional argument cannot follow named argument",
						Location: call.Pos(),
					}
				}
				positional = append(positional, arg)
			}
		}
	}

	var candidates []*Function

	for _, fun := range funs {
		args := fun.InArgs()
		var defaults int
		var variadic bool
		known := map[string]struct{}{}
		for _, arg := range args {
			if arg.HasDefault {
				defaults += 1
			}
			if arg.Mode == ast.FuncParamVariadic {
				variadic = true
				defaults += 1
			}
			if arg.Name != "" {
				known[arg.Name] = struct{}{}
			}
		}

		if variadic {
			if (len(named) + len(positional)) < (len(args) - defaults) {
				continue
			}
		} else {
			if (len(named) + len(positional)) > len(args) {
				continue
			}
			if (len(named) + len(positional)) < (len(args) - defaults) {
				continue
			}
		}

		// Validate that the provided named arguments exist in the function
		var unknownArgName bool
		for _, expr := range named {
			if expr.Name != nil {
				if _, found := known[*expr.Name]; !found {
					unknownArgName = true
				}
			}
		}
		if unknownArgName {
			continue
		}

		candidate := fun
		candidates = append(candidates, &candidate)
	}

	if len(candidates) > 0 {
		return c.bestFuncMatch(candidates, positional, named), nil
	}

	var sig []string
	for range call.Args.Items {
		sig = append(sig, "unknown")
	}

	return nil, &sqlerr.Error{
		Code:     "42883",
		Message:  fmt.Sprintf("function %s(%s) does not exist", call.Func.Name, strings.Join(sig, ", ")),
		Location: call.Pos(),
		// Hint: "No function matches the given name and argument types. You might need to add explicit type casts.",
	}
}

// bestFuncMatch picks, among the overloads that accept the call's arguments,
// the one whose argument types match the types the call's arguments are
// known to have: a column's type or a cast's target. A call
// whose argument types are unknown (a parameter, say) keeps the first
// candidate, as before, so sum(float_column) resolves to the double
// precision overload instead of the first catalog entry for sum (#3966).
func (c *Catalog) bestFuncMatch(candidates []*Function, positional []ast.Node, named []*ast.NamedArgExpr) *Function {
	positionalTypes := make([]string, len(positional))
	for i, arg := range positional {
		positionalTypes[i] = c.callArgType(arg)
	}

	namedTypes := map[string]string{}
	for _, expr := range named {
		if expr.Name != nil {
			namedTypes[strings.ToLower(*expr.Name)] = c.callArgType(expr.Arg)
		}
	}

	best := candidates[0]
	bestScore := -1
	for _, fun := range candidates {
		score := 0
		for i, arg := range fun.InArgs() {
			actual := ""
			if i < len(positionalTypes) {
				actual = positionalTypes[i]
			} else if arg.Name != "" {
				actual = namedTypes[strings.ToLower(arg.Name)]
			}
			if actual != "" && arg.Type != nil && normalizeTypeName(arg.Type.Name) == actual {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = fun, score
		}
	}

	return best
}

// callArgType returns the normalized type of a call argument where the
// catalog can tell it without a query scope: a cast target, a
// nested call's return type, or a column of a catalog table. Anything else
// (a parameter, an ambiguous column) is unknown, and "" says so.
func (c *Catalog) callArgType(node ast.Node) string {
	switch n := node.(type) {
	case *ast.TypeCast:
		if n.TypeName != nil {
			return normalizeTypeName(typeNameOf(n.TypeName))
		}
	case *ast.ColumnRef:
		return c.columnRefType(n)
	case *ast.FuncCall:
		if fun, err := c.ResolveFuncCall(n); err == nil && fun.ReturnType != nil {
			return normalizeTypeName(fun.ReturnType.Name)
		}
	}

	return ""
}

// columnRefType resolves a column reference against the catalog's tables:
// the column's type when every match agrees on it, and "" when no table, or
// tables that disagree, have the column.
func (c *Catalog) columnRefType(ref *ast.ColumnRef) string {
	var parts []string
	if ref.Fields != nil {
		for _, item := range ref.Fields.Items {
			if s, ok := item.(*ast.String); ok {
				parts = append(parts, s.Str)
			}
		}
	}

	var schemaName, tableName, columnName string
	switch len(parts) {
	case 1:
		columnName = parts[0]
	case 2:
		tableName, columnName = parts[0], parts[1]
	case 3:
		schemaName, tableName, columnName = parts[0], parts[1], parts[2]
	default:
		return ""
	}

	found := map[string]struct{}{}
	matchedTable := false
	for _, ns := range c.schemasToSearch(schemaName) {
		s, err := c.getSchema(ns)
		if err != nil {
			continue
		}
		for _, tbl := range s.Tables {
			if tableName != "" && tbl.Rel != nil && !strings.EqualFold(tbl.Rel.Name, tableName) {
				continue
			}
			if tableName != "" {
				matchedTable = true
			}
			for _, col := range tbl.Columns {
				if strings.EqualFold(col.Name, columnName) {
					found[normalizeTypeName(col.Type.Name)] = struct{}{}
				}
			}
		}
	}

	// A qualified name whose qualifier is a query alias (from foo f) names no
	// catalog table: fall back to the column alone, which is still exact
	// when every table that has it agrees on its type.
	if tableName != "" && !matchedTable && schemaName == "" {
		return c.columnRefType(&ast.ColumnRef{Fields: &ast.List{Items: []ast.Node{&ast.String{Str: columnName}}}})
	}

	if len(found) == 1 {
		for name := range found {
			return name
		}
	}

	return ""
}

// typeNameOf returns a type name's last qualified part: parsers that fill
// Names (CAST(x AS REAL) arrives as [pg_catalog float4]) leave Name empty.
func typeNameOf(tn *ast.TypeName) string {
	if tn.Name != "" {
		return tn.Name
	}

	name := ""
	if tn.Names != nil {
		for _, item := range tn.Names.Items {
			if s, ok := item.(*ast.String); ok {
				name = s.Str
			}
		}
	}

	return name
}

// normalizeTypeName folds the spellings of a type used by parsers and
// catalogs (float, float8 and double precision are one type) so a call's
// argument type can be compared with an overload's.
func normalizeTypeName(name string) string {
	name = strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(name))), " ")
	name = strings.TrimPrefix(name, "pg_catalog.")

	switch name {
	case "float", "float8", "double", "double precision":
		return "double precision"
	case "float4", "real":
		return "real"
	case "int", "int4", "integer":
		return "integer"
	case "int2", "smallint":
		return "smallint"
	case "int8", "bigint":
		return "bigint"
	case "bool", "boolean":
		return "boolean"
	}

	return name
}

func (c *Catalog) GetTable(rel *ast.TableName) (Table, error) {
	_, table, err := c.getTable(rel)
	if table == nil {
		return Table{}, err
	} else {
		return *table, err
	}
}
