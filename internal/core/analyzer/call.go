package analyzer

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// analyzeCall types a CALL. Its arguments line up with every parameter of the
// procedure, output ones included, and the output parameters are the columns
// of the one row it returns.
func (a *analyzer) analyzeCall(s *ast.CallStmt) error {
	f := s.FuncCall
	if f == nil || f.Func == nil || f.Func.Name == "" {
		return fmt.Errorf("call: missing name")
	}
	a.scope = &scope{}

	args := make([]callArg, 0, len(listItems(f.Args)))
	for _, item := range listItems(f.Args) {
		arg := callArg{val: item}
		if named, ok := item.(*ast.NamedArgExpr); ok && named.Name != nil {
			arg.name, arg.val = *named.Name, named.Arg
		}
		t, err := a.typeExpr(arg.val)
		if err != nil {
			return fmt.Errorf("call: %w", err)
		}
		arg.oid = t.typeOID
		if arg.oid != 0 {
			arg.chain = a.cat.ResolutionChain(arg.oid)
		}
		args = append(args, arg)
	}

	schema := f.Func.Schema
	if schema == "" {
		schema = "public"
	}
	procs, err := a.cat.FindProcedures(schema, f.Func.Name)
	if err != nil {
		return err
	}
	if len(procs) == 0 && f.Func.Schema == "" {
		// A search path can make a procedure in another schema visible.
		procs, err = a.cat.FindProcedures("", f.Func.Name)
		if err != nil {
			return err
		}
	}
	if len(procs) == 0 {
		// As with a function, the schema may not hold every procedure the
		// database has, so an unknown one leaves its arguments untyped.
		return nil
	}
	proc, params, ok := a.pickProcedure(procs, args)
	if !ok {
		return fmt.Errorf("no procedure %q takes the arguments given", f.Func.Name)
	}

	for i, arg := range args {
		param := proc.Args[params[i]]
		pr, ok := arg.val.(*ast.ParamRef)
		if !ok {
			pr = castParamRef(arg.val)
		}
		if pr == nil {
			continue
		}
		if !a.isPolymorphicOID(param.TypeOID) {
			t := exprType{typeOID: param.TypeOID}
			// VARIADIC before the last argument passes the whole array.
			if param.Mode == "v" && f.FuncVariadic && i == len(args)-1 {
				t = a.arrayOf(t)
			}
			a.inferParam(pr, t)
		}
		if cur := a.params[pr.Number]; cur.Name == "" {
			cur.Name = param.Name
			a.params[pr.Number] = cur
		}
	}

	for _, param := range proc.Args {
		if param.Mode != "o" && param.Mode != "b" {
			continue
		}
		// Nothing says a procedure sets an output parameter.
		t := exprType{typeOID: param.TypeOID, nullable: true}
		col := core.Column{Name: param.Name, TypeOID: t.typeOID}
		if col.Name == "" {
			col.Name = fmt.Sprintf("column%d", len(a.columns)+1)
		}
		col.DataType, col.IsArray = a.typeNameOf(t)
		col.Type = a.typeExprOf(t)
		a.columns = append(a.columns, col)
	}
	return nil
}

// callArg is an argument of a CALL, with the name it was passed by, if any.
type callArg struct {
	name  string
	val   ast.Node
	oid   int64
	chain []int64
}

// pickProcedure chooses the procedure whose parameters the arguments match
// best, and returns the index of the parameter each argument is for.
func (a *analyzer) pickProcedure(procs []core.Procedure, args []callArg) (core.Procedure, []int, bool) {
	var best core.Procedure
	var bestParams []int
	bestScore := -1
	for _, proc := range procs {
		params, ok := bindCallArgs(proc, args)
		if !ok {
			continue
		}
		score := 0
		for i, arg := range args {
			score += a.matchArg(arg.oid, arg.chain, proc.Args[params[i]].TypeOID)
		}
		if score > bestScore {
			best, bestParams, bestScore = proc, params, score
		}
	}
	return best, bestParams, bestScore >= 0
}

// bindCallArgs lines the arguments of a CALL up with a procedure's
// parameters, and reports whether they fit: each argument has a parameter,
// and each parameter without an argument has a default or is variadic.
func bindCallArgs(proc core.Procedure, args []callArg) ([]int, bool) {
	params := make([]int, len(args))
	bound := make([]bool, len(proc.Args))
	for i, arg := range args {
		at := -1
		if arg.name == "" {
			at = i
			if last := len(proc.Args) - 1; i > last && last >= 0 && proc.Args[last].Mode == "v" {
				at = last
			}
		} else {
			for j, param := range proc.Args {
				if param.Name == arg.name {
					at = j
					break
				}
			}
		}
		if at < 0 || at >= len(proc.Args) || (bound[at] && proc.Args[at].Mode != "v") {
			return nil, false
		}
		params[i], bound[at] = at, true
	}
	for j, param := range proc.Args {
		if !bound[j] && !param.HasDefault && param.Mode != "v" {
			return nil, false
		}
	}
	return params, true
}
