package gotype

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/codegen/sdk"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// duckdbType maps a DuckDB type to the Go type github.com/duckdb/duckdb-go
// hands database/sql for it. The driver returns a LIST or ARRAY as a slice
// of any, a STRUCT as a map by field name and a MAP as its own ordered
// map, and offers duckdb.Composite to decode a list into a typed slice, so
// a list column is a Composite of the slice its elements make. A Composite
// is not accepted as a query argument, while the driver binds a slice as a
// list and its own types as themselves, so a list parameter is the slice
// itself. DECIMAL, INTERVAL and BIT come back as the driver's structs and
// map to those; a UUID comes back as its bytes, which uuid.UUID scans. The
// driver binds neither a Decimal nor a pointer to a map, so a DECIMAL
// parameter is passed as its text, which DuckDB casts, and a STRUCT
// parameter as a map. An ENUM comes back as a string, which the type
// generated for it scans and binds. The driver can't bind a list of enums,
// so that parameter is passed as its text too, such as "[sad, ok]". JSON
// comes back decoded, as whatever value the document holds, which only any
// holds, and is bound from its text, so a JSON parameter is a string.
func duckdbType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column, param bool) goast.Expr {
	t, nullable := columnType(col)
	place := duckdbScan
	if param {
		place = duckdbParam
	}
	// An ENUM(...) without a name of its own goes by the one the column was
	// given for it.
	enum := func(name string) string {
		if name == "enum" {
			name = sdk.DataType(col.Type)
		}
		return enumStructName(req, options, name)
	}
	return duckdbGoType(options, enum, t, nullable, place)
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

func duckdbGoType(options *opts.Options, enum func(name string) string, t *plugin.TypeExpr, nullable bool, place duckdbPlace) goast.Expr {
	null := func(typ, nullTyp string) goast.Expr {
		if place == duckdbNested {
			nullTyp = ""
		}
		return nullableGoType(options, nullable, typ, nullTyp)
	}
	driver := func(typ, nullTyp string) goast.Expr {
		if place == duckdbNested {
			return goast.Name("any")
		}
		return nullableGoType(options, nullable, typ, nullTyp)
	}

	switch typeExprName(t) {
	case "array", "list":
		elem := typeExprArg(t, 0)
		typ := goast.Type("[]any")
		if elem != nil {
			if place == duckdbParam && isDuckDBEnum(enum, elem) {
				return null("string", "sql.NullString")
			}
			typ = goast.SliceOf(duckdbGoType(options, enum, elem, elem.Nullable, duckdbNested))
		}
		if place == duckdbScan {
			return &goast.IndexExpr{X: goast.Name("duckdb.Composite"), Indices: []goast.Expr{typ}}
		}
		return typ

	case "struct":
		// The driver binds a nil map as a struct of nulls rather than as
		// NULL, so a nullable STRUCT parameter takes a map or a bare nil.
		if place == duckdbParam {
			if nullable {
				return goast.Name("any")
			}
			return goast.Type("map[string]any")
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
		return goast.Type("*big.Int")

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
		return goast.Name("any")

	case "bit", "bitstring":
		return driver("duckdb.Bit", "")

	case "blob", "bytea", "binary", "varbinary":
		return goast.Type("[]byte")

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
		if name := enum(t.GetName()); name != "" {
			return null(name, "Null"+name)
		}
		if typeExprName(t) == "enum" {
			return null("string", "sql.NullString")
		}
		return goast.Name("any")
	}
}

// isDuckDBEnum reports whether a list's element is an enum, however deep the
// list is nested.
func isDuckDBEnum(enum func(name string) string, t *plugin.TypeExpr) bool {
	for t != nil && (typeExprName(t) == "list" || typeExprName(t) == "array") {
		t = typeExprArg(t, 0)
	}
	return typeExprName(t) == "enum" || enum(t.GetName()) != ""
}
