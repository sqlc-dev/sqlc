package golang

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/inflection"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

type duckdbTableColKey struct {
	schema string
	table  string
	column string
}

type duckdbTableColResolved struct {
	goType   string
	typeExpr *plugin.TypeExpr
	notNull  bool
}

type duckdbStructScope struct {
	parentGoName   string
	colOrFieldName string
	singularize    bool
	isModel        bool
	tableCols      map[duckdbTableColKey]duckdbTableColResolved
	defaultSchema  string
	reserve        func(base string) string
	emit           func(Struct)
}

// duckdbType maps a DuckDB type to the Go type github.com/duckdb/duckdb-go
// hands database/sql for it. The driver returns a LIST or ARRAY as a slice
// of any, a STRUCT as a map by field name and a MAP as its own ordered
// map, and offers duckdb.Composite to decode a list into a typed slice, so
// a list column is a Composite of the slice its elements make. When a list's
// element STRUCT carries labelled field metadata, the Go result type uses a
// generated struct with pointer fields and mapstructure tags instead of
// map[string]any. A Composite is not accepted as a query argument, while the
// driver binds a slice as a list and its own types as themselves, so a list
// parameter is the slice itself. DECIMAL, INTERVAL and BIT come back as the
// driver's structs and map to those; a UUID comes back as its bytes, which
// uuid.UUID scans. The driver binds neither a Decimal nor a pointer to a
// map, so a DECIMAL parameter is passed as its text, which DuckDB casts,
// and a STRUCT parameter as a map. An ENUM is reported by the name it was
// created with, which the catalog does not yet carry, so it maps to any
// until it does. JSON comes back decoded, as whatever value the document
// holds, which only any holds, and is bound from its text, so a JSON
// parameter is a string.
func duckdbType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column, param bool, scope *duckdbStructScope) string {
	t, nullable := columnType(col)
	if !param && scope != nil && scope.tableCols != nil && col.Table != nil {
		schema := scope.defaultSchema
		if col.Table.Schema != "" {
			schema = col.Table.Schema
		}
		origName := col.OriginalName
		if origName == "" {
			origName = col.Name
		}
		key := duckdbTableColKey{schema: schema, table: col.Table.Name, column: origName}
		if resolved, ok := scope.tableCols[key]; ok && sameDuckDBTypeExpr(col.TypeExpr, resolved.typeExpr) {
			if resolved.notNull == col.NotNull || duckdbHasNestedStruct(t) {
				return resolved.goType
			}
		}
	}
	if param {
		return duckdbGoType(options, t, nullable, duckdbParam, nil)
	}
	return duckdbGoType(options, t, nullable, duckdbScan, scope)
}

func duckdbHasNestedStruct(t *plugin.TypeExpr) bool {
	if typeExprName(t) != "array" && typeExprName(t) != "list" {
		return false
	}
	return duckdbTypeExprHasLabelledStruct(typeExprArg(t, 0))
}

func duckdbTypeExprHasLabelledStruct(t *plugin.TypeExpr) bool {
	if t == nil {
		return false
	}
	switch typeExprName(t) {
	case "array", "list":
		return duckdbTypeExprHasLabelledStruct(typeExprArg(t, 0))
	case "struct":
		args := t.GetArgs()
		if len(args) == 0 {
			return false
		}
		for _, arg := range args {
			if arg.GetLabel() == "" || arg.GetType() == nil {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func sameDuckDBTypeExpr(a, b *plugin.TypeExpr) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Name != b.Name || len(a.Args) != len(b.Args) {
		return false
	}
	for i := range a.Args {
		if !proto.Equal(a.Args[i], b.Args[i]) {
			return false
		}
	}
	return true
}

// duckdbPlace is where a value of the type goes: scanned from a row,
// passed as a query argument, or decoded inside a Composite, where the
// driver's own types are not decoded and a nullable value is a pointer.
type duckdbPlace int

const (
	duckdbScan duckdbPlace = iota
	duckdbParam
	duckdbNested
)

func duckdbGoType(options *opts.Options, t *plugin.TypeExpr, nullable bool, place duckdbPlace, scope *duckdbStructScope) string {
	null := func(typ, nullTyp string) string {
		if place == duckdbNested {
			nullTyp = ""
		}
		return nullableGoType(options, nullable, typ, nullTyp)
	}
	driver := func(typ, nullTyp string) string {
		if place == duckdbNested {
			return "any"
		}
		return nullableGoType(options, nullable, typ, nullTyp)
	}

	switch typeExprName(t) {
	case "array", "list":
		elem := typeExprArg(t, 0)
		var typ string
		if elem == nil {
			typ = "[]any"
		} else {
			var elemScope *duckdbStructScope
			if scope != nil {
				next := *scope
				next.singularize = true
				elemScope = &next
			}
			typ = "[]" + duckdbGoType(options, elem, elem.Nullable, duckdbNested, elemScope)
		}
		if place == duckdbScan {
			return "duckdb.Composite[" + typ + "]"
		}
		return typ

	case "struct":
		// The driver binds a nil map as a struct of nulls rather than as
		// NULL, so a nullable STRUCT parameter takes a map or a bare nil.
		if place == duckdbParam {
			if nullable {
				return "any"
			}
			return "map[string]any"
		}
		if place == duckdbNested && scope != nil && scope.reserve != nil && scope.emit != nil {
			if structName, ok := duckdbNestedStruct(options, t, scope); ok {
				// DuckDB list elements and nested struct fields can always be
				// SQL NULL even when the TypeExpr omits Nullable; pointer
				// elements preserve the distinction between a NULL element and
				// a struct whose fields are all NULL.
				return "*" + structName
			}
		}
		return null("map[string]any", "")

	case "map":
		return driver("duckdb.Map", "")

	case "boolean", "bool", "logical":
		return null("bool", "sql.NullBool")

	case "tinyint", "int1":
		return null("int8", "sql.NullInt16")

	case "smallint", "int2", "short":
		return null("int16", "sql.NullInt16")

	case "integer", "int", "int4", "signed":
		return null("int32", "sql.NullInt32")

	case "bigint", "int8", "long":
		return null("int64", "sql.NullInt64")

	case "utinyint":
		return null("uint8", "sql.NullByte")

	case "usmallint":
		return null("uint16", "")

	case "uinteger":
		return null("uint32", "")

	case "ubigint":
		return null("uint64", "")

	case "hugeint", "uhugeint", "bignum":
		return "*big.Int"

	case "float", "float4", "real":
		return null("float32", "sql.NullFloat64")

	case "double", "float8":
		return null("float64", "sql.NullFloat64")

	case "decimal", "numeric":
		if place == duckdbParam {
			return null("string", "sql.NullString")
		}
		return driver("duckdb.Decimal", "")

	case "varchar", "char", "bpchar", "text", "string":
		return null("string", "sql.NullString")

	case "json":
		if place == duckdbParam {
			return null("string", "sql.NullString")
		}
		return "any"

	case "bit", "bitstring":
		return driver("duckdb.Bit", "")

	case "blob", "bytea", "binary", "varbinary":
		return "[]byte"

	case "date",
		"timestamp", "datetime", "timestamp_s", "timestamp_ms", "timestamp_ns",
		"timestamp with time zone", "timestamptz", "timestamptz_ns",
		"time", "time with time zone", "timetz", "time_ns":
		return null("time.Time", "sql.NullTime")

	case "interval":
		return driver("duckdb.Interval", "")

	case "uuid":
		return driver("uuid.UUID", "uuid.NullUUID")

	default:
		return "any"
	}
}

func duckdbNestedStruct(options *opts.Options, t *plugin.TypeExpr, scope *duckdbStructScope) (string, bool) {
	args := t.GetArgs()
	if len(args) == 0 {
		return "", false
	}
	for _, arg := range args {
		if arg.GetLabel() == "" || arg.GetType() == nil {
			return "", false
		}
	}

	baseName := duckdbElementStructBaseName(options, scope.parentGoName, scope.colOrFieldName, scope.singularize)
	structName := scope.reserve(baseName)

	reserveField := makeNameReserver(make(map[string]struct{}, len(args)))
	fields := make([]Field, 0, len(args))
	for i, arg := range args {
		label := arg.GetLabel()
		fieldName := reserveField(duckdbStructFieldName(label, i, options))
		tags := map[string]string{
			"mapstructure": label,
		}
		if options.EmitDbTags {
			tags["db"] = label
		}
		if options.EmitJsonTags {
			tags["json"] = JSONTagName(label, options)
		}
		childScope := &duckdbStructScope{
			parentGoName:   structName,
			colOrFieldName: label,
			singularize:    false,
			isModel:        scope.isModel,
			reserve:        scope.reserve,
			emit:           scope.emit,
		}
		// DuckDB struct fields have no NOT NULL constraint and can always be
		// NULL; duckdb.Composite uses mapstructure, which preserves NULLs on
		// pointer fields.
		fieldType := duckdbGoType(options, arg.GetType(), true, duckdbNested, childScope)
		fields = append(fields, Field{
			Name:   fieldName,
			DBName: label,
			Type:   fieldType,
			Tags:   tags,
		})
	}

	scope.emit(Struct{
		Name:    structName,
		Fields:  fields,
		IsModel: scope.isModel,
	})
	return structName, true
}

func duckdbElementStructBaseName(options *opts.Options, parentGoName, name string, singularize bool) string {
	var suffix string
	if rename := options.Rename[name]; rename != "" {
		suffix = rename
	} else {
		raw := name
		if singularize {
			raw = inflection.Singular(inflection.SingularParams{
				Name:       raw,
				Exclusions: options.InflectionExcludeTableNames,
			})
		}
		suffix = StructName(raw, options)
	}
	if suffix == "" {
		suffix = "Item"
	}
	return exportGoTypeName(parentGoName + suffix)
}

func exportGoTypeName(name string) string {
	if name == "" {
		return "StructItem"
	}
	if ast.IsExported(name) && token.IsIdentifier(name) {
		return name
	}
	r, size := utf8.DecodeRuneInString(name)
	if unicode.IsLetter(r) {
		if upper := unicode.ToUpper(r); unicode.IsUpper(upper) {
			candidate := string(upper) + name[size:]
			if ast.IsExported(candidate) && token.IsIdentifier(candidate) {
				return candidate
			}
		}
	}
	var candidate string
	if strings.HasPrefix(name, "_") {
		candidate = "Struct" + name
	} else {
		candidate = "Struct_" + name
	}
	if token.IsIdentifier(candidate) {
		return candidate
	}
	var b strings.Builder
	b.WriteString("Struct_")
	for _, ch := range name {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' {
			b.WriteRune(ch)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func duckdbStructFieldName(label string, index int, options *opts.Options) string {
	name := StructName(label, options)
	if name == "" {
		return fmt.Sprintf("Field_%d", index+1)
	}
	if !ast.IsExported(name) {
		if strings.HasPrefix(name, "_") {
			return "Field" + name
		}
		return "Field_" + name
	}
	return name
}

func makeNameReserver(used map[string]struct{}) func(string) string {
	return func(base string) string {
		candidate := base
		for suffix := 2; ; suffix++ {
			if _, exists := used[candidate]; !exists {
				used[candidate] = struct{}{}
				return candidate
			}
			candidate = fmt.Sprintf("%s_%d", base, suffix)
		}
	}
}
