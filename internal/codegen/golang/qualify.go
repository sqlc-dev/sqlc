package golang

import "strings"

func transformType(t string, leaf func(string) string) string {
	var prefix strings.Builder
	rest := t
	for {
		if strings.HasPrefix(rest, "[]") {
			prefix.WriteString("[]")
			rest = rest[2:]
			continue
		}
		if strings.HasPrefix(rest, "*") {
			prefix.WriteString("*")
			rest = rest[1:]
			continue
		}
		break
	}
	if key, val, ok := splitMapType(rest); ok {
		return prefix.String() + "map[" + transformType(key, leaf) + "]" + transformType(val, leaf)
	}
	if typ, args, ok := splitGenericType(rest); ok {
		typ = leaf(typ)
		transformed := make([]string, len(args))
		for i, arg := range args {
			transformed[i] = transformType(arg, leaf)
		}
		return prefix.String() + typ + "[" + strings.Join(transformed, ", ") + "]"
	}
	return prefix.String() + leaf(rest)
}

// stripQualifier removes a leading slice/pointer prefix and the given
// `pkg.` qualifier from a Go type expression, including inside map and
// generic type arguments. When the qualifier is empty or absent from the
// type, the input is returned unchanged.
func stripQualifier(t, qualifier string) string {
	if qualifier == "" || t == "" {
		return t
	}
	return transformType(t, func(name string) string {
		return strings.TrimPrefix(name, qualifier)
	})
}

// modelTypeSet is the set of Go type names that live in the models file.
type modelTypeSet map[string]struct{}

// buildModelTypeSet returns the set of type names that are declared in
// models.go for the current codegen invocation.
func buildModelTypeSet(enums []Enum, structs []Struct) modelTypeSet {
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

// qualifyType prefixes a Go type expression with `qualifier` when the bare
// type name belongs to `models`. Slice, pointer, map and generic type
// arguments are qualified recursively. When qualifier is empty (i.e. models
// live in the queries package), the input is returned unchanged.
func qualifyType(t string, models modelTypeSet, qualifier string) string {
	if qualifier == "" || t == "" || len(models) == 0 {
		return t
	}
	return transformType(t, func(name string) string {
		if _, ok := models[name]; ok {
			return qualifier + name
		}
		return name
	})
}
