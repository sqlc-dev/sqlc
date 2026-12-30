package goast

import (
	"fmt"
	"reflect"
)

// Inspect calls f for n and then, if f returns true, for each of the node's
// children in turn.
func Inspect(n Node, f func(Node) bool) {
	if !f(n) {
		return
	}
	mapChildren(shallowCopy(n), func(child Node) Node {
		Inspect(child, f)
		return child
	})
}

// Rewrite returns a copy of the tree under n in which every node is replaced
// with the result of calling f on it. n itself is not changed.
//
// f gets a node after its children have been rewritten. The node is a copy, so
// f can change its fields and return it, return another node in its place, or
// return it as it is. Returning nil removes an element of a list, such as a
// statement or a parameter, and clears any other field. Rewrite panics if the
// replacement can't stand where the original did, such as an expression for a
// statement.
func Rewrite(n Node, f func(Node) Node) Node {
	n = shallowCopy(n)
	mapChildren(n, func(child Node) Node {
		return Rewrite(child, f)
	})
	return f(n)
}

// shallowCopy copies n but not its children. All nodes are pointers to
// structs.
func shallowCopy(n Node) Node {
	v := reflect.ValueOf(n).Elem()
	out := reflect.New(v.Type())
	out.Elem().Set(v)
	return out.Interface().(Node)
}

// mapChildren replaces each direct child of n with the result of calling f
// on it, without changing the lists that hold them. Every node that has
// children needs a case here.
func mapChildren(n Node, f func(Node) Node) {
	switch n := n.(type) {
	case *File:
		groups := make([][]*Import, len(n.Imports))
		for i, group := range n.Imports {
			groups[i] = mapList(group, f)
		}
		n.Imports = groups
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

// mapList maps a list of children into a new one.
func mapList[T Node](list []T, f func(Node) Node) []T {
	if list == nil {
		return nil
	}
	out := make([]T, 0, len(list))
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
