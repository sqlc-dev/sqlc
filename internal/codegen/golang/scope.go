package golang

import (
	"slices"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/metadata"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// nameSet holds the identifiers that are taken in some scope.
type nameSet map[string]struct{}

func (s nameSet) add(names ...string) {
	for _, name := range names {
		s[name] = struct{}{}
	}
}

func (s nameSet) has(name string) bool {
	_, found := s[name]
	return found
}

// argScope is the names the arguments of a query's method can't have: the
// method's own variables, and the constant with the query's SQL. An argument
// named like the constant would shadow it, and the caller's value would run as
// the query.
func argScope(query *plugin.Query, options *opts.Options, constantName string) nameSet {
	scope := localNames(query, options)
	if query.Cmd != metadata.CmdCopyFrom {
		scope.add(constantName)
	}
	return scope
}

// localNames is the variables the emit_*.go files declare in a query's method,
// next to its arguments. The list is kept by hand, so a variable added to one
// of those methods has to be added here too.
func localNames(query *plugin.Query, options *opts.Options) nameSet {
	pgx := opts.ParseDriver(options.SqlPackage).IsPGX()
	scope := nameSet{}
	scope.add("ctx")
	if options.EmitMethodsWithDbArgument {
		scope.add("db")
	}
	if !pgx {
		for _, p := range query.Params {
			if p.Column.IsSqlcSlice {
				scope.add("query", "queryParams")
			}
		}
	}
	switch query.Cmd {
	case metadata.CmdOne:
		scope.add("row", "err")
		if !returnsSingleColumn(query) {
			scope.add("i")
		}
	case metadata.CmdMany:
		scope.add("rows", "err", "items")
	case metadata.CmdExec:
		scope.add("err")
	case metadata.CmdExecRows, metadata.CmdExecLastId:
		scope.add("result", "err")
	case metadata.CmdExecResult:
		if options.WrapErrors {
			scope.add("result", "err")
		}
	case metadata.CmdBatchExec, metadata.CmdBatchMany, metadata.CmdBatchOne:
		scope.add("batch", "br")
	case metadata.CmdCopyFrom:
		if !pgx {
			scope.add("pr", "pw", "rh", "result", "err", "w", "e")
		}
	}
	return scope
}

// retScope is the names the variable a single column is scanned into can't
// have.
func retScope(query *plugin.Query, options *opts.Options, arg QueryValue) nameSet {
	scope := nameSet{}
	switch query.Cmd {
	case metadata.CmdOne:
		scope = localNames(query, options)
		// The variable lives in the same scope as the query's arguments, so
		// reusing an argument's name would cause Scan to overwrite the input
		// and leak it back to the caller on sql.ErrNoRows (see
		// sqlc-dev/sqlc#4354).
		for _, p := range arg.Pairs() {
			scope.add(p.Name)
		}
	case metadata.CmdMany, metadata.CmdBatchMany:
		// The variable is declared in the loop over the rows.
		scope.add("rows", "items")
	case metadata.CmdBatchOne:
		scope.add("b", "f", "t", "row", "err")
	}
	return scope
}

func returnsSingleColumn(query *plugin.Query) bool {
	return len(query.Columns) == 1 && query.Columns[0].EmbedTable == nil
}

// freeArgName is name, or a name made from it if that one is taken.
func freeArgName(name string, taken ...nameSet) string {
	if anyHas(taken, name) {
		name = toCamelCase("arg_" + name)
	}
	return freeName(name, taken...)
}

// freeName is name, with a suffix if that one is taken.
func freeName(name string, taken ...nameSet) string {
	for anyHas(taken, name) {
		name += "_2"
	}
	return name
}

func anyHas(sets []nameSet, name string) bool {
	return slices.ContainsFunc(sets, func(s nameSet) bool { return s.has(name) })
}

// nameArgs names the arguments of a method that takes each parameter on its
// own.
func nameArgs(fields []Field, scope nameSet) {
	names := nameSet{}
	for i := range fields {
		fields[i].ArgName = escape(toLowerCase(fields[i].Name))
		names.add(fields[i].ArgName)
	}
	for i := range fields {
		if f := &fields[i]; scope.has(f.ArgName) {
			f.ArgName = freeArgName(f.ArgName, scope, names)
			names.add(f.ArgName)
		}
	}
}
