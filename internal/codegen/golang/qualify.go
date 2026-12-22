package golang

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/emit"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// renameType replaces the name of the type that t is, or is a slice of or a
// pointer to, with the result of calling rename on it.
func renameType(t goast.Expr, rename func(name goast.Expr) goast.Expr) goast.Expr {
	switch t := t.(type) {
	case *goast.Ident, *goast.SelectorExpr:
		return rename(t)
	case *goast.StarExpr:
		return goast.Ptr(renameType(t.X, rename))
	case *goast.ArrayType:
		if t.Len == nil {
			return goast.SliceOf(renameType(t.Elem, rename))
		}
	}
	return t
}

// stripQualifier removes the given package from the name of the type, or the
// type that it is a slice of or a pointer to.
func stripQualifier(t goast.Expr, qualifier string) goast.Expr {
	return renameType(t, func(name goast.Expr) goast.Expr {
		if sel, ok := name.(*goast.SelectorExpr); ok && goast.String(sel.X) == qualifier {
			return goast.Name(sel.Sel)
		}
		return name
	})
}

// modelTypeSet is the set of Go type names that live in the models file.
type modelTypeSet map[string]struct{}

// buildModelTypeSet returns the set of type names that are declared in
// models.go for the current codegen invocation.
func buildModelTypeSet(enums []emit.Enum, structs []emit.Struct) modelTypeSet {
	set := make(modelTypeSet, len(enums)*4+len(structs))
	for _, e := range enums {
		set[e.Name] = struct{}{}
		set["Null"+e.Name] = struct{}{}
	}
	for _, s := range structs {
		if s.IsModel {
			set[s.Name] = struct{}{}
		}
	}
	return set
}

// qualifyType adds the package to the name of the type, or the type that it is
// a slice of or a pointer to, when that belongs to `models`. When qualifier is
// empty (i.e. models live in the queries package), the type stays the same.
func qualifyType(t goast.Expr, models modelTypeSet, qualifier string) goast.Expr {
	if qualifier == "" {
		return t
	}
	return renameType(t, func(name goast.Expr) goast.Expr {
		if typ, ok := name.(*goast.Ident); ok {
			if _, ok := models[typ.Name]; ok {
				return goast.Select(goast.Name(qualifier), typ.Name)
			}
		}
		return name
	})
}
