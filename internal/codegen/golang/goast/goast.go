// Package goast is a small syntax tree for the Go code that sqlc generates.
//
// The nodes are named after their counterparts in go/ast and hold the same
// information, with two differences that make the tree easier to generate and
// to transform:
//
//   - Nodes have no positions. Comments belong to the node they describe, so
//     a transform can add, move or drop a node without the comments around it
//     ending up somewhere else.
//   - The few line breaks that gofmt leaves to the author, such as whether a
//     call's arguments hang on lines of their own, are fields of the node.
//
// A generator builds a [File] out of nodes, using the constructors in this
// package where they read better than a composite literal:
//
//	&goast.FuncDecl{
//		Recv: goast.NewParam("q", "*Queries"),
//		Name: "Ping",
//		Type: goast.Signature(goast.Params("ctx", "context.Context"), "error"),
//		Body: []goast.Stmt{
//			goast.Define("_, err", goast.Call("q.db.ExecContext", goast.Name("ctx"), goast.Str("SELECT 1"))),
//			goast.Return(goast.Name("err")),
//		},
//	}
//
// Every node has one place in the tree. To use an expression twice, build it
// twice, or a transform that changes one use changes the other as well.
//
// Transforms change the tree with [Inspect] and [Rewrite], and [Format]
// renders it as gofmt'd source.
package goast

import "go/token"

// Node is any node of the tree.
type Node interface{ node() }

// Expr is an expression or a type.
type Expr interface {
	Node
	expr()
}

// Stmt is a statement in a function body.
type Stmt interface {
	Node
	stmt()
}

// Decl is a top-level declaration.
type Decl interface {
	Node
	decl()
}

// Doc is a comment, one entry per line. The lines hold everything that
// follows the slashes, so ordinary prose starts with a space; see [Comment].
type Doc []string

// File is a Go source file.
type File struct {
	BuildTags string // The //go:build constraint, if any.
	Header    Doc    // Printed above the package clause, apart from it.
	Package   string
	Imports   [][]*Import // Groups, separated by a blank line.
	Decls     []Decl
}

// Import is one import. Name is empty unless the import is renamed.
type Import struct {
	Name string
	Path string
}

// Declarations.
type (
	// FuncDecl is a function, or a method when Recv is set.
	FuncDecl struct {
		Doc  Doc
		Recv *Param
		Name string
		Type *FuncType
		Body []Stmt
	}

	// TypeDecl is a type definition: type Name Type.
	TypeDecl struct {
		Doc  Doc
		Name string
		Type Expr
	}

	// ValueDecl declares constants or variables. It is also a statement.
	ValueDecl struct {
		Doc     Doc
		Tok     token.Token // token.CONST or token.VAR
		Grouped bool        // Parenthesized; implied unless there is one spec.
		Specs   []*ValueSpec
	}

	// ValueSpec is one constant or variable: Name Type = Value. Either Type
	// or Value may be nil.
	ValueSpec struct {
		Name  string
		Type  Expr
		Value Expr
	}
)

// Expressions.
type (
	// Ident is a single identifier.
	Ident struct{ Name string }

	// BasicLit is a literal, held as Go source.
	BasicLit struct{ Text string }

	// Raw is source text the tree does not model.
	Raw struct{ Text string }

	// SelectorExpr is X.Sel.
	SelectorExpr struct {
		X   Expr
		Sel string
	}

	// CallExpr is Fun(Args...).
	CallExpr struct {
		Fun      Expr
		Args     []Expr
		Ellipsis bool // The last argument is followed by "...".
		Hanging  int  // How many trailing arguments go on lines of their own.
	}

	// CompositeLit is Type{Elts...}.
	CompositeLit struct {
		Type      Expr
		Elts      []Expr
		Multiline bool // Each element goes on a line of its own.
	}

	// KeyValueExpr is Key: Value, an element of a composite literal.
	KeyValueExpr struct {
		Key   Expr
		Value Expr
	}

	// FuncLit is a function literal.
	FuncLit struct {
		Type    *FuncType
		Body    []Stmt
		OneLine bool // Keep the body, one simple statement, on the same line.
	}

	// UnaryExpr is Op X.
	UnaryExpr struct {
		Op token.Token
		X  Expr
	}

	// BinaryExpr is X Op Y. The printer adds no parentheses; see ParenExpr.
	BinaryExpr struct {
		X  Expr
		Op token.Token
		Y  Expr
	}

	// ParenExpr is (X).
	ParenExpr struct{ X Expr }

	// StarExpr is *X, a pointer type or a dereference.
	StarExpr struct{ X Expr }

	// IndexExpr is X[Indices...], an index or an instantiated generic type.
	IndexExpr struct {
		X       Expr
		Indices []Expr
	}

	// SliceExpr is X[Low:High]. Either bound may be nil.
	SliceExpr struct {
		X         Expr
		Low, High Expr
	}
)

// Types. Identifiers, selectors, StarExpr and IndexExpr are types as well.
type (
	// ArrayType is []Elem, or [Len]Elem when Len is set.
	ArrayType struct {
		Len  Expr
		Elem Expr
	}

	// MapType is map[Key]Value.
	MapType struct {
		Key   Expr
		Value Expr
	}

	// FuncType is a function's parameters and results.
	FuncType struct {
		Params  []*Param
		Results []Expr
	}

	// Param is a parameter or a receiver. Name may be empty.
	Param struct {
		Name     string
		Type     Expr
		Variadic bool
	}

	// StructType is a struct type.
	StructType struct{ Fields []*Field }

	// Field is a struct field. Tag is the text between the backquotes and
	// Comment follows the field on the same line.
	Field struct {
		Doc     Doc
		Name    string
		Type    Expr
		Tag     string
		Comment string
	}

	// InterfaceType is an interface type.
	InterfaceType struct{ Methods []*Method }

	// Method is one method of an interface.
	Method struct {
		Doc  Doc
		Name string
		Type *FuncType
	}
)

// Statements.
type (
	// CommentStmt is a comment on lines of its own in a function body.
	CommentStmt struct{ Doc Doc }

	// ExprStmt is an expression, usually a call, used as a statement.
	ExprStmt struct{ X Expr }

	// AssignStmt is Lhs Tok Rhs, where Tok is token.ASSIGN or token.DEFINE.
	AssignStmt struct {
		Lhs []Expr
		Tok token.Token
		Rhs []Expr
	}

	// IncDecStmt is X++ or X--.
	IncDecStmt struct {
		X   Expr
		Tok token.Token
	}

	// ReturnStmt is a return.
	ReturnStmt struct{ Results []Expr }

	// ContinueStmt is a continue without a label.
	ContinueStmt struct{}

	// DeferStmt is a deferred call.
	DeferStmt struct{ Call Expr }

	// GoStmt starts a goroutine.
	GoStmt struct{ Call Expr }

	// IfStmt is an if statement. Init may be nil and Else empty.
	IfStmt struct {
		Init Stmt
		Cond Expr
		Body []Stmt
		Else []Stmt
	}

	// ForStmt is a for loop. Init, Cond and Post may be nil.
	ForStmt struct {
		Init Stmt
		Cond Expr
		Post Stmt
		Body []Stmt
	}

	// RangeStmt is for Key, Value := range X.
	RangeStmt struct {
		Key, Value string
		X          Expr
		Body       []Stmt
	}

	// SwitchStmt is an expression switch. Tag may be nil.
	SwitchStmt struct {
		Tag   Expr
		Cases []*CaseClause
	}

	// TypeSwitchStmt is switch Bind := X.(type).
	TypeSwitchStmt struct {
		Bind  string
		X     Expr
		Cases []*CaseClause
	}

	// CaseClause is one case of a switch.
	CaseClause struct {
		List      []Expr
		Default   bool // The default case, for which List is unused.
		Multiline bool // Each expression goes on a line of its own.
		Body      []Stmt
	}
)

func (*File) node()           {}
func (*Import) node()         {}
func (*FuncDecl) node()       {}
func (*TypeDecl) node()       {}
func (*ValueDecl) node()      {}
func (*ValueSpec) node()      {}
func (*Ident) node()          {}
func (*BasicLit) node()       {}
func (*Raw) node()            {}
func (*SelectorExpr) node()   {}
func (*CallExpr) node()       {}
func (*CompositeLit) node()   {}
func (*KeyValueExpr) node()   {}
func (*FuncLit) node()        {}
func (*UnaryExpr) node()      {}
func (*BinaryExpr) node()     {}
func (*ParenExpr) node()      {}
func (*StarExpr) node()       {}
func (*IndexExpr) node()      {}
func (*SliceExpr) node()      {}
func (*ArrayType) node()      {}
func (*MapType) node()        {}
func (*FuncType) node()       {}
func (*Param) node()          {}
func (*StructType) node()     {}
func (*Field) node()          {}
func (*InterfaceType) node()  {}
func (*Method) node()         {}
func (*CommentStmt) node()    {}
func (*ExprStmt) node()       {}
func (*AssignStmt) node()     {}
func (*IncDecStmt) node()     {}
func (*ReturnStmt) node()     {}
func (*ContinueStmt) node()   {}
func (*DeferStmt) node()      {}
func (*GoStmt) node()         {}
func (*IfStmt) node()         {}
func (*ForStmt) node()        {}
func (*RangeStmt) node()      {}
func (*SwitchStmt) node()     {}
func (*TypeSwitchStmt) node() {}
func (*CaseClause) node()     {}

func (*FuncDecl) decl()  {}
func (*TypeDecl) decl()  {}
func (*ValueDecl) decl() {}

func (*Ident) expr()         {}
func (*BasicLit) expr()      {}
func (*Raw) expr()           {}
func (*SelectorExpr) expr()  {}
func (*CallExpr) expr()      {}
func (*CompositeLit) expr()  {}
func (*KeyValueExpr) expr()  {}
func (*FuncLit) expr()       {}
func (*UnaryExpr) expr()     {}
func (*BinaryExpr) expr()    {}
func (*ParenExpr) expr()     {}
func (*StarExpr) expr()      {}
func (*IndexExpr) expr()     {}
func (*SliceExpr) expr()     {}
func (*ArrayType) expr()     {}
func (*MapType) expr()       {}
func (*FuncType) expr()      {}
func (*StructType) expr()    {}
func (*InterfaceType) expr() {}

func (*ValueDecl) stmt()      {}
func (*CommentStmt) stmt()    {}
func (*ExprStmt) stmt()       {}
func (*AssignStmt) stmt()     {}
func (*IncDecStmt) stmt()     {}
func (*ReturnStmt) stmt()     {}
func (*ContinueStmt) stmt()   {}
func (*DeferStmt) stmt()      {}
func (*GoStmt) stmt()         {}
func (*IfStmt) stmt()         {}
func (*ForStmt) stmt()        {}
func (*RangeStmt) stmt()      {}
func (*SwitchStmt) stmt()     {}
func (*TypeSwitchStmt) stmt() {}
