package goast

import (
	"bytes"
	"fmt"
	"go/format"
	"go/token"
	"strconv"
)

// Format renders the file as gofmt'd source. When the tree doesn't make a
// valid file it returns the error along with the source as it was before
// formatting.
func Format(f *File) ([]byte, error) {
	var p printer
	p.file(f)
	src, err := format.Source(p.Bytes())
	if err != nil {
		return p.Bytes(), err
	}
	return src, nil
}

// String is x as Go source, before formatting. It is empty if x is nil.
func String(x Expr) string {
	if x == nil {
		return ""
	}
	var p printer
	p.expr(x)
	return p.String()
}

// Equal reports whether x and y are the same source.
func Equal(x, y Expr) bool {
	return String(x) == String(y)
}

// printer writes a node's tokens and line breaks. Indentation, alignment and
// the spacing within a line are left to gofmt.
type printer struct{ bytes.Buffer }

// print writes strings as they are and nodes as source.
func (p *printer) print(args ...any) {
	for _, arg := range args {
		switch arg := arg.(type) {
		case string:
			p.WriteString(arg)
		case token.Token:
			p.WriteString(arg.String())
		case Expr:
			p.expr(arg)
		default:
			panic(fmt.Sprintf("goast: can't print %T", arg))
		}
	}
}

func (p *printer) doc(doc Doc) {
	for _, line := range doc {
		p.print("//", line, "\n")
	}
}

func (p *printer) file(f *File) {
	if f.BuildTags != "" {
		p.print("//go:build ", f.BuildTags, "\n\n")
	}
	if len(f.Header) > 0 {
		p.doc(f.Header)
		p.print("\n")
	}
	p.print("package ", f.Package, "\n\n")
	p.imports(f.Imports)
	for _, d := range f.Decls {
		p.decl(d)
		p.print("\n\n")
	}
}

func (p *printer) imports(groups [][]*Import) {
	total := 0
	for _, group := range groups {
		total += len(group)
	}
	if total == 0 {
		return
	}
	p.print("import (\n")
	for _, group := range groups {
		for _, imp := range group {
			if imp.Name != "" {
				p.print(imp.Name, " ")
			}
			p.print(strconv.Quote(imp.Path), "\n")
		}
		p.print("\n")
	}
	p.print(")\n\n")
}

func (p *printer) decl(d Decl) {
	switch d := d.(type) {
	case *FuncDecl:
		p.doc(d.Doc)
		p.print("func ")
		if d.Recv != nil {
			p.print("(")
			p.param(d.Recv)
			p.print(") ")
		}
		p.print(d.Name)
		p.signature(d.Type)
		p.print(" ")
		p.block(d.Body)
	case *TypeDecl:
		p.doc(d.Doc)
		p.print("type ", d.Name, " ", d.Type)
	case *ValueDecl:
		p.valueDecl(d)
	default:
		panic(fmt.Sprintf("goast: unexpected declaration %T", d))
	}
}

func (p *printer) valueDecl(d *ValueDecl) {
	p.doc(d.Doc)
	p.print(d.Tok, " ")
	grouped := d.Grouped || len(d.Specs) != 1
	if grouped {
		p.print("(\n")
	}
	for i, spec := range d.Specs {
		if i > 0 {
			p.print("\n")
		}
		p.print(spec.Name)
		if spec.Type != nil {
			p.print(" ", spec.Type)
		}
		if spec.Value != nil {
			p.print(" = ", spec.Value)
		}
	}
	if grouped {
		p.print("\n)")
	}
}

func (p *printer) param(param *Param) {
	if param.Name != "" {
		p.print(param.Name, " ")
	}
	if param.Variadic {
		p.print("...")
	}
	p.print(param.Type)
}

func (p *printer) signature(t *FuncType) {
	p.print("(")
	for i, param := range t.Params {
		if i > 0 {
			p.print(", ")
		}
		p.param(param)
	}
	p.print(")")
	switch len(t.Results) {
	case 0:
	case 1:
		p.print(" ", t.Results[0])
	default:
		p.print(" (")
		p.exprs(t.Results)
		p.print(")")
	}
}

func (p *printer) exprs(list []Expr) {
	for i, x := range list {
		if i > 0 {
			p.print(", ")
		}
		p.print(x)
	}
}

// lines writes each expression on a line of its own, with a trailing comma.
func (p *printer) lines(list []Expr) {
	p.print("\n")
	for _, x := range list {
		p.print(x, ",\n")
	}
}

func (p *printer) expr(x Expr) {
	switch x := x.(type) {
	case *Ident:
		p.print(x.Name)
	case *BasicLit:
		p.print(x.Text)
	case *Raw:
		p.print(x.Text)
	case *SelectorExpr:
		p.print(x.X, ".", x.Sel)
	case *CallExpr:
		p.call(x)
	case *CompositeLit:
		p.print(x.Type, "{")
		if x.Multiline {
			p.lines(x.Elts)
		} else {
			p.exprs(x.Elts)
		}
		p.print("}")
	case *KeyValueExpr:
		p.print(x.Key, ": ", x.Value)
	case *FuncLit:
		p.print("func")
		p.signature(x.Type)
		p.print(" ")
		if x.OneLine && len(x.Body) == 1 {
			p.print("{ ")
			p.stmt(x.Body[0])
			p.print(" }")
		} else {
			p.block(x.Body)
		}
	case *UnaryExpr:
		p.print(x.Op, x.X)
	case *BinaryExpr:
		p.print(x.X, " ", x.Op, " ", x.Y)
	case *ParenExpr:
		p.print("(", x.X, ")")
	case *StarExpr:
		p.print("*", x.X)
	case *IndexExpr:
		p.print(x.X, "[")
		p.exprs(x.Indices)
		p.print("]")
	case *SliceExpr:
		p.print(x.X, "[")
		if x.Low != nil {
			p.print(x.Low)
		}
		p.print(":")
		if x.High != nil {
			p.print(x.High)
		}
		p.print("]")
	case *ArrayType:
		p.print("[")
		if x.Len != nil {
			p.print(x.Len)
		}
		p.print("]", x.Elem)
	case *MapType:
		p.print("map[", x.Key, "]", x.Value)
	case *FuncType:
		p.print("func")
		p.signature(x)
	case *StructType:
		p.print("struct {\n")
		for _, field := range x.Fields {
			p.field(field)
		}
		p.print("}")
	case *InterfaceType:
		p.print("interface {\n")
		for _, method := range x.Methods {
			p.doc(method.Doc)
			p.print(method.Name)
			p.signature(method.Type)
			p.print("\n")
		}
		p.print("}")
	default:
		panic(fmt.Sprintf("goast: unexpected expression %T", x))
	}
}

func (p *printer) call(x *CallExpr) {
	p.print(x.Fun, "(")
	inline := max(len(x.Args)-x.Hanging, 0)
	p.exprs(x.Args[:inline])
	if hanging := x.Args[inline:]; len(hanging) > 0 {
		if inline > 0 {
			p.print(",")
		}
		for _, arg := range hanging[:len(hanging)-1] {
			p.print("\n", arg, ",")
		}
		p.print("\n", hanging[len(hanging)-1])
	}
	if x.Ellipsis {
		p.print("...")
	}
	if x.Hanging > 0 && len(x.Args) > 0 {
		p.print(",\n")
	}
	p.print(")")
}

func (p *printer) field(field *Field) {
	p.doc(field.Doc)
	if field.Name != "" {
		p.print(field.Name, " ")
	}
	p.print(field.Type)
	if field.Tag != "" {
		p.print(" `", field.Tag, "`")
	}
	if field.Comment != "" {
		p.print(" // ", field.Comment)
	}
	p.print("\n")
}

func (p *printer) block(body []Stmt) {
	p.print("{\n")
	p.stmts(body)
	p.print("}")
}

func (p *printer) stmts(body []Stmt) {
	for _, s := range body {
		p.stmt(s)
		p.print("\n")
	}
}

func (p *printer) stmt(s Stmt) {
	switch s := s.(type) {
	case *ValueDecl:
		p.valueDecl(s)
	case *CommentStmt:
		for i, line := range s.Doc {
			if i > 0 {
				p.print("\n")
			}
			p.print("//", line)
		}
	case *ExprStmt:
		p.print(s.X)
	case *AssignStmt:
		p.exprs(s.Lhs)
		p.print(" ", s.Tok, " ")
		p.exprs(s.Rhs)
	case *IncDecStmt:
		p.print(s.X, s.Tok)
	case *ReturnStmt:
		p.print("return ")
		p.exprs(s.Results)
	case *ContinueStmt:
		p.print("continue")
	case *DeferStmt:
		p.print("defer ", s.Call)
	case *GoStmt:
		p.print("go ", s.Call)
	case *IfStmt:
		p.print("if ")
		if s.Init != nil {
			p.stmt(s.Init)
			p.print("; ")
		}
		p.print(s.Cond, " ")
		p.block(s.Body)
		if len(s.Else) > 0 {
			p.print(" else ")
			p.block(s.Else)
		}
	case *ForStmt:
		p.print("for ")
		if s.Init != nil || s.Post != nil {
			if s.Init != nil {
				p.stmt(s.Init)
			}
			p.print("; ")
			if s.Cond != nil {
				p.print(s.Cond)
			}
			p.print("; ")
			if s.Post != nil {
				p.stmt(s.Post)
			}
		} else if s.Cond != nil {
			p.print(s.Cond)
		}
		p.print(" ")
		p.block(s.Body)
	case *RangeStmt:
		p.print("for ")
		switch {
		case s.Value != "":
			p.print(s.Key, ", ", s.Value, " := ")
		case s.Key != "":
			p.print(s.Key, " := ")
		}
		p.print("range ", s.X, " ")
		p.block(s.Body)
	case *SwitchStmt:
		p.print("switch ")
		if s.Tag != nil {
			p.print(s.Tag, " ")
		}
		p.cases(s.Cases)
	case *TypeSwitchStmt:
		p.print("switch ")
		if s.Bind != "" {
			p.print(s.Bind, " := ")
		}
		p.print(s.X, ".(type) ")
		p.cases(s.Cases)
	default:
		panic(fmt.Sprintf("goast: unexpected statement %T", s))
	}
}

func (p *printer) cases(clauses []*CaseClause) {
	p.print("{\n")
	for _, c := range clauses {
		if c.Default {
			p.print("default")
		} else {
			p.print("case ")
			for i, x := range c.List {
				if i > 0 && c.Multiline {
					p.print(",\n")
				} else if i > 0 {
					p.print(", ")
				}
				p.print(x)
			}
		}
		p.print(":\n")
		p.stmts(c.Body)
	}
	p.print("}")
}
