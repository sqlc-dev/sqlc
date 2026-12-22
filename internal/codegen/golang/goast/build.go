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

// Name is a possibly qualified name: "err", "q.db" or "sql.Named". It is for
// a name that is spelled out in the generator. Use [NewIdent] for a name that
// comes from somewhere else, and [Select] to pick a field or a method by one.
func Name(name string) Expr {
	first, rest, _ := strings.Cut(name, ".")
	var x Expr = &Ident{Name: first}
	for rest != "" {
		first, rest, _ = strings.Cut(rest, ".")
		x = &SelectorExpr{X: x, Sel: first}
	}
	return x
}

// NewIdent is a single identifier with the given name, taken as it is.
func NewIdent(name string) *Ident {
	return &Ident{Name: name}
}

// Select is x followed by a selector for each of the names: x.name1.name2.
func Select(x Expr, names ...string) Expr {
	for _, name := range names {
		x = &SelectorExpr{X: x, Sel: name}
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

// Type is the type written as src, such as "map[string]*time.Time". It is for
// a type that is spelled out in the generator or its configuration. Build a
// type out of others with [Ptr], [SliceOf] and [MapOf].
func Type(src string) Expr {
	x, err := parser.ParseExpr(src)
	if err != nil {
		// Whatever is wrong with it, Format reports in context.
		return &Raw{Text: src}
	}
	return convertType(src, x)
}

// Types is a list of types, each written as Go source.
func Types(srcs ...string) []Expr {
	out := make([]Expr, len(srcs))
	for i, src := range srcs {
		out[i] = Type(src)
	}
	return out
}

// convertType converts x, which was parsed from src. A part of it that has no
// node of its own is kept as source.
func convertType(src string, x ast.Expr) Expr {
	convert := func(x ast.Expr) Expr { return convertType(src, x) }
	switch x := x.(type) {
	case *ast.Ident:
		return &Ident{Name: x.Name}
	case *ast.BasicLit:
		return &BasicLit{Text: x.Value}
	case *ast.SelectorExpr:
		return &SelectorExpr{X: convert(x.X), Sel: x.Sel.Name}
	case *ast.StarExpr:
		return Ptr(convert(x.X))
	case *ast.ArrayType:
		if x.Len == nil {
			return SliceOf(convert(x.Elt))
		}
		return &ArrayType{Len: convert(x.Len), Elem: convert(x.Elt)}
	case *ast.MapType:
		return MapOf(convert(x.Key), convert(x.Value))
	case *ast.IndexExpr:
		return &IndexExpr{X: convert(x.X), Indices: []Expr{convert(x.Index)}}
	case *ast.IndexListExpr:
		out := &IndexExpr{X: convert(x.X)}
		for _, index := range x.Indices {
			out.Indices = append(out.Indices, convert(index))
		}
		return out
	}
	// Positions in a parsed expression are offsets into src that start at 1.
	return &Raw{Text: src[x.Pos()-1 : x.End()-1]}
}

// Ptr is the type *elem.
func Ptr(elem Expr) *StarExpr {
	return &StarExpr{X: elem}
}

// SliceOf is the type []elem.
func SliceOf(elem Expr) *ArrayType {
	return &ArrayType{Elem: elem}
}

// MapOf is the type map[key]value.
func MapOf(key, value Expr) *MapType {
	return &MapType{Key: key, Value: value}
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
	return &CallExpr{Fun: Select(x, method), Args: args}
}

// NewParam is a parameter. The name may be empty.
func NewParam(name string, typ Expr) *Param {
	return &Param{Name: name, Type: typ}
}

// Params is a parameter list, given as alternating names and types. The types
// are written as Go source, and start with "..." for a variadic parameter.
func Params(pairs ...string) []*Param {
	out := make([]*Param, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		typ, variadic := strings.CutPrefix(pairs[i+1], "...")
		out = append(out, &Param{Name: pairs[i], Type: Type(typ), Variadic: variadic})
	}
	return out
}

// Signature is a function type whose results are written as Go source. Use a
// [FuncType] literal for results that are built out of other types.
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
