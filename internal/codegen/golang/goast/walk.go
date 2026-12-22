package goast

import "fmt"

// Inspect calls f for n and then, as long as f returns true, for each of the
// node's children in turn. f may change the fields of the node it is given;
// the children visited are the ones the node has when f returns.
func Inspect(n Node, f func(Node) bool) {
	if !f(n) {
		return
	}
	mapChildren(n, func(child Node) Node {
		Inspect(child, f)
		return child
	})
}

// Rewrite replaces every node under n, and then n itself, with the result of
// calling f on it, and returns the new root. f sees a node after its children
// have been rewritten, and returns the node it was given to leave it alone.
// The tree is changed in place.
//
// Returning nil removes an element of a list, such as a statement or a
// parameter, and clears any other field. Rewrite panics if the replacement
// can't stand where the original did, such as an expression for a statement.
func Rewrite(n Node, f func(Node) Node) Node {
	mapChildren(n, func(child Node) Node {
		return Rewrite(child, f)
	})
	return f(n)
}

// mapChildren replaces each direct child of n with the result of calling f
// on it. Every node that has children needs a case here.
func mapChildren(n Node, f func(Node) Node) {
	switch n := n.(type) {
	case *File:
		for i := range n.Imports {
			n.Imports[i] = mapList(n.Imports[i], f)
		}
		n.Decls = mapList(n.Decls, f)

	case *FuncDecl:
		n.Recv = mapPtr(n.Recv, f)
		n.Type = mapPtr(n.Type, f)
		n.Body = mapList(n.Body, f)
	case *TypeDecl:
		n.Type = mapOne(n.Type, f)
	case *ValueDecl:
		n.Specs = mapList(n.Specs, f)
	case *ValueSpec:
		n.Type = mapOne(n.Type, f)
		n.Value = mapOne(n.Value, f)

	case *SelectorExpr:
		n.X = mapOne(n.X, f)
	case *CallExpr:
		n.Fun = mapOne(n.Fun, f)
		n.Args = mapList(n.Args, f)
	case *CompositeLit:
		n.Type = mapOne(n.Type, f)
		n.Elts = mapList(n.Elts, f)
	case *KeyValueExpr:
		n.Key = mapOne(n.Key, f)
		n.Value = mapOne(n.Value, f)
	case *FuncLit:
		n.Type = mapPtr(n.Type, f)
		n.Body = mapList(n.Body, f)
	case *UnaryExpr:
		n.X = mapOne(n.X, f)
	case *BinaryExpr:
		n.X = mapOne(n.X, f)
		n.Y = mapOne(n.Y, f)
	case *ParenExpr:
		n.X = mapOne(n.X, f)
	case *StarExpr:
		n.X = mapOne(n.X, f)
	case *IndexExpr:
		n.X = mapOne(n.X, f)
		n.Indices = mapList(n.Indices, f)
	case *SliceExpr:
		n.X = mapOne(n.X, f)
		n.Low = mapOne(n.Low, f)
		n.High = mapOne(n.High, f)

	case *ArrayType:
		n.Len = mapOne(n.Len, f)
		n.Elem = mapOne(n.Elem, f)
	case *MapType:
		n.Key = mapOne(n.Key, f)
		n.Value = mapOne(n.Value, f)
	case *FuncType:
		n.Params = mapList(n.Params, f)
		n.Results = mapList(n.Results, f)
	case *Param:
		n.Type = mapOne(n.Type, f)
	case *StructType:
		n.Fields = mapList(n.Fields, f)
	case *Field:
		n.Type = mapOne(n.Type, f)
	case *InterfaceType:
		n.Methods = mapList(n.Methods, f)
	case *Method:
		n.Type = mapPtr(n.Type, f)

	case *ExprStmt:
		n.X = mapOne(n.X, f)
	case *AssignStmt:
		n.Lhs = mapList(n.Lhs, f)
		n.Rhs = mapList(n.Rhs, f)
	case *IncDecStmt:
		n.X = mapOne(n.X, f)
	case *ReturnStmt:
		n.Results = mapList(n.Results, f)
	case *DeferStmt:
		n.Call = mapOne(n.Call, f)
	case *GoStmt:
		n.Call = mapOne(n.Call, f)
	case *IfStmt:
		n.Init = mapOne(n.Init, f)
		n.Cond = mapOne(n.Cond, f)
		n.Body = mapList(n.Body, f)
		n.Else = mapList(n.Else, f)
	case *ForStmt:
		n.Init = mapOne(n.Init, f)
		n.Cond = mapOne(n.Cond, f)
		n.Post = mapOne(n.Post, f)
		n.Body = mapList(n.Body, f)
	case *RangeStmt:
		n.X = mapOne(n.X, f)
		n.Body = mapList(n.Body, f)
	case *SwitchStmt:
		n.Tag = mapOne(n.Tag, f)
		n.Cases = mapList(n.Cases, f)
	case *TypeSwitchStmt:
		n.X = mapOne(n.X, f)
		n.Cases = mapList(n.Cases, f)
	case *CaseClause:
		n.List = mapList(n.List, f)
		n.Body = mapList(n.Body, f)

	case *Import, *Ident, *BasicLit, *Raw, *CommentStmt, *ContinueStmt:
		// No children.
	default:
		panic(fmt.Sprintf("goast: unexpected node %T", n))
	}
}

// mapOne maps a child held in an interface, which is nil when it is absent.
func mapOne[T Node](child T, f func(Node) Node) T {
	if any(child) == nil {
		return child
	}
	return replacement(child, f(child))
}

// mapPtr maps a child held as a pointer to its concrete type.
func mapPtr[T any, P interface {
	*T
	Node
}](child P, f func(Node) Node) P {
	if child == nil {
		return nil
	}
	return replacement(child, f(child))
}

func mapList[T Node](list []T, f func(Node) Node) []T {
	out := list[:0]
	for _, child := range list {
		if n := f(child); n != nil {
			out = append(out, replacement(child, n))
		}
	}
	return out
}

func replacement[T Node](old T, n Node) T {
	if n == nil {
		var none T
		return none
	}
	t, ok := n.(T)
	if !ok {
		panic(fmt.Sprintf("goast: can't replace %T with %T", old, n))
	}
	return t
}
