package goast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// Comment is text as a comment, with a space between the slashes and each
// line.
func Comment(text string) Doc {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = " " + line
	}
	return lines
}

// Name is a possibly qualified name: "err", "q.db" or "sql.Named".
func Name(name string) Expr {
	first, rest, _ := strings.Cut(name, ".")
	var x Expr = &Ident{Name: first}
	for rest != "" {
		first, rest, _ = strings.Cut(rest, ".")
		x = &SelectorExpr{X: x, Sel: first}
	}
	return x
}

// Names is a list of names.
func Names(names ...string) []Expr {
	out := make([]Expr, len(names))
	for i, name := range names {
		out[i] = Name(name)
	}
	return out
}

// Type is the type written as src, such as "map[string]*time.Time".
func Type(src string) Expr {
	x, err := parser.ParseExpr(src)
	if err != nil {
		// Whatever is wrong with it, Format reports in context.
		return &Raw{Text: src}
	}
	if t, ok := convertType(x); ok {
		return t
	}
	return &Raw{Text: src}
}

// Types is a list of types.
func Types(srcs ...string) []Expr {
	out := make([]Expr, len(srcs))
	for i, src := range srcs {
		out[i] = Type(src)
	}
	return out
}

func convertType(x ast.Expr) (Expr, bool) {
	switch x := x.(type) {
	case *ast.Ident:
		return &Ident{Name: x.Name}, true
	case *ast.BasicLit:
		return &BasicLit{Text: x.Value}, true
	case *ast.SelectorExpr:
		pkg, ok := convertType(x.X)
		return &SelectorExpr{X: pkg, Sel: x.Sel.Name}, ok
	case *ast.StarExpr:
		elem, ok := convertType(x.X)
		return &StarExpr{X: elem}, ok
	case *ast.ArrayType:
		elem, ok := convertType(x.Elt)
		if !ok || x.Len == nil {
			return &ArrayType{Elem: elem}, ok
		}
		n, ok := convertType(x.Len)
		return &ArrayType{Len: n, Elem: elem}, ok
	case *ast.MapType:
		key, ok := convertType(x.Key)
		if !ok {
			return nil, false
		}
		value, ok := convertType(x.Value)
		return &MapType{Key: key, Value: value}, ok
	case *ast.IndexExpr:
		return convertGeneric(x.X, x.Index)
	case *ast.IndexListExpr:
		return convertGeneric(x.X, x.Indices...)
	}
	return nil, false
}

func convertGeneric(x ast.Expr, args ...ast.Expr) (Expr, bool) {
	generic, ok := convertType(x)
	if !ok {
		return nil, false
	}
	out := &IndexExpr{X: generic}
	for _, arg := range args {
		t, ok := convertType(arg)
		if !ok {
			return nil, false
		}
		out.Indices = append(out.Indices, t)
	}
	return out, true
}

// Str is an interpreted string literal with the value s.
func Str(s string) *BasicLit {
	return &BasicLit{Text: strconv.Quote(s)}
}

// RawStr is a raw string literal with the value s. A raw string can't hold a
// backquote, so each one is concatenated from an interpreted string.
func RawStr(s string) Expr {
	parts := strings.Split(s, "`")
	var x Expr = &BasicLit{Text: "`" + parts[0] + "`"}
	for _, part := range parts[1:] {
		x = &BinaryExpr{X: x, Op: token.ADD, Y: Str("`")}
		x = &BinaryExpr{X: x, Op: token.ADD, Y: &BasicLit{Text: "`" + part + "`"}}
	}
	return x
}

// Int is an integer literal.
func Int(n int) *BasicLit {
	return &BasicLit{Text: strconv.Itoa(n)}
}

// Addr is &x.
func Addr(x Expr) *UnaryExpr {
	return &UnaryExpr{Op: token.AND, X: x}
}

// Not is !x.
func Not(x Expr) *UnaryExpr {
	return &UnaryExpr{Op: token.NOT, X: x}
}

// Binary is x op y.
func Binary(x Expr, op token.Token, y Expr) *BinaryExpr {
	return &BinaryExpr{X: x, Op: op, Y: y}
}

// Call calls the function with a possibly qualified name.
func Call(fun string, args ...Expr) *CallExpr {
	return &CallExpr{Fun: Name(fun), Args: args}
}

// CallMethod calls a method on x.
func CallMethod(x Expr, method string, args ...Expr) *CallExpr {
	return &CallExpr{Fun: &SelectorExpr{X: x, Sel: method}, Args: args}
}

// NewParam is a parameter whose type is written as typ, which starts with
// "..." for a variadic one. The name may be empty.
func NewParam(name, typ string) *Param {
	elem, variadic := strings.CutPrefix(typ, "...")
	return &Param{Name: name, Type: Type(elem), Variadic: variadic}
}

// Params is a parameter list, given as alternating names and types.
func Params(pairs ...string) []*Param {
	out := make([]*Param, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, NewParam(pairs[i], pairs[i+1]))
	}
	return out
}

// Signature is a function type whose results are written as Go types.
func Signature(params []*Param, results ...string) *FuncType {
	return &FuncType{Params: params, Results: Types(results...)}
}

// Const declares a single constant.
func Const(name string, value Expr) *ValueDecl {
	return &ValueDecl{Tok: token.CONST, Specs: []*ValueSpec{{Name: name, Value: value}}}
}

// Var declares a single variable. Either typ or value may be nil.
func Var(name string, typ, value Expr) *ValueDecl {
	return &ValueDecl{Tok: token.VAR, Specs: []*ValueSpec{{Name: name, Type: typ, Value: value}}}
}

// Define is lhs := rhs, where lhs is a comma-separated list of names.
func Define(lhs string, rhs ...Expr) *AssignStmt {
	return &AssignStmt{Lhs: Names(splitNames(lhs)...), Tok: token.DEFINE, Rhs: rhs}
}

// Assign is lhs = rhs, where lhs is a comma-separated list of names.
func Assign(lhs string, rhs ...Expr) *AssignStmt {
	return &AssignStmt{Lhs: Names(splitNames(lhs)...), Tok: token.ASSIGN, Rhs: rhs}
}

func splitNames(list string) []string {
	names := strings.Split(list, ",")
	for i, name := range names {
		names[i] = strings.TrimSpace(name)
	}
	return names
}

// Return returns the results.
func Return(results ...Expr) *ReturnStmt {
	return &ReturnStmt{Results: results}
}

// If is an if statement without an initializer or an else branch.
func If(cond Expr, body ...Stmt) *IfStmt {
	return &IfStmt{Cond: cond, Body: body}
}
