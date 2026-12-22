package goast

import (
	"go/token"
	"reflect"
	"testing"
)

// The end-to-end cases cover the nodes and the printer through the code sqlc
// generates. They can't show that the walker reaches every child of every
// node, since a child it misses only matters to a transform that looks for
// it, so these tests do.

// everyNode is a file with at least one node of each type.
func everyNode() *File {
	block := []Stmt{&ContinueStmt{}}
	return &File{
		Package: "p",
		Imports: [][]*Import{{{Path: "fmt"}}},
		Decls: []Decl{
			&TypeDecl{Name: "S", Type: &StructType{Fields: []*Field{{Name: "f", Type: Type("map[string][2]*pkg.List[int]")}}}},
			&TypeDecl{Name: "I", Type: &InterfaceType{Methods: []*Method{{Name: "M", Type: Signature(Params("a", "...any"), "error")}}}},
			&TypeDecl{Name: "R", Type: Type("struct{}")},
			Var("v", Name("int"), Int(1)),
			&FuncDecl{
				Recv: NewParam("s", "*S"),
				Name: "F",
				Type: Signature(Params("x", "any"), "error"),
				Body: []Stmt{
					&CommentStmt{Doc: Comment("comment")},
					&GoStmt{Call: Call("f")},
					&DeferStmt{Call: CallMethod(&ParenExpr{X: Name("a")}, "Close")},
					&IfStmt{Init: Define("a", Name("b")), Cond: Not(Name("a")), Body: block, Else: []Stmt{Return(Name("b"))}},
					&ForStmt{Init: Define("i", Int(0)), Cond: Binary(Name("i"), token.LSS, Int(9)), Post: &IncDecStmt{X: Name("i"), Tok: token.INC}, Body: block},
					&RangeStmt{Key: "_", Value: "r", X: &SliceExpr{X: Name("rows"), Low: Int(1), High: Int(2)}, Body: block},
					&SwitchStmt{Tag: Name("a"), Cases: []*CaseClause{{List: Names("b", "c"), Body: block}}},
					&TypeSwitchStmt{Bind: "t", X: Name("x"), Cases: []*CaseClause{{Default: true, Body: block}}},
					&ExprStmt{X: &CallExpr{Fun: &FuncLit{Type: Signature(nil), Body: block}}},
					Return(&CompositeLit{Type: Name("T"), Elts: []Expr{&KeyValueExpr{Key: Name("k"), Value: RawStr("a`b")}}}),
				},
			},
		},
	}
}

var nodeType = reflect.TypeFor[Node]()

// nodes collects every node reachable from v through any field.
func nodes(v reflect.Value, seen map[Node]bool) {
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Pointer && v.Type().Implements(nodeType) {
			seen[v.Interface().(Node)] = true
		}
		nodes(v.Elem(), seen)
	case reflect.Slice:
		for i := range v.Len() {
			nodes(v.Index(i), seen)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			nodes(v.Field(i), seen)
		}
	}
}

func TestWalkReachesEveryNode(t *testing.T) {
	f := everyNode()
	want := map[Node]bool{}
	nodes(reflect.ValueOf(f), want)

	inspected, rewritten := map[Node]bool{}, map[Node]bool{}
	Inspect(f, func(n Node) bool {
		inspected[n] = true
		return true
	})
	Rewrite(f, func(n Node) Node {
		rewritten[n] = true
		return n
	})
	for n := range want {
		if !inspected[n] {
			t.Errorf("Inspect missed %T %+v", n, n)
		}
		if !rewritten[n] {
			t.Errorf("Rewrite missed %T %+v", n, n)
		}
	}
	if _, err := Format(f); err != nil {
		t.Errorf("Format failed after rewriting nothing: %s", err)
	}
}

func TestRewrite(t *testing.T) {
	f := &File{Package: "p", Decls: []Decl{&FuncDecl{
		Name: "f",
		Type: Signature(Params("a", "old.T", "b", "int"), "old.T"),
		Body: []Stmt{
			&ExprStmt{X: Call("log")},
			Return(Call("old.New", Name("a"))),
		},
	}}}
	Rewrite(f, func(n Node) Node {
		switch n := n.(type) {
		case *Ident:
			if n.Name == "old" {
				return Name("new")
			}
		case *Param:
			if n.Name == "b" {
				return nil
			}
		case *ExprStmt:
			return nil
		}
		return n
	})
	got, err := Format(f)
	if err != nil {
		t.Fatal(err)
	}
	want := "package p\n\nfunc f(a new.T) new.T {\n\treturn new.New(a)\n}\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
