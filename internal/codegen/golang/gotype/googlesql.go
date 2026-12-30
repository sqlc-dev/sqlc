package gotype

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// googlesqlType maps a Spanner GoogleSQL type to the Go type
// github.com/googleapis/go-sql-spanner hands database/sql for it. The
// driver decodes the elements of an ARRAY into the Null-prefixed types of
// cloud.google.com/go/spanner unless it is told to decode them natively,
// so an array column is a slice of those. NUMERIC and JSON have no
// database/sql wrapper and take the spanner package's; a DATE is a civil
// date.
func googlesqlType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) goast.Expr {
	t, nullable := columnType(col)
	if typeExprName(t) == "array" {
		elem := typeExprArg(t, 0)
		if elem == nil {
			return goast.Type("[]any")
		}
		return goast.SliceOf(googlesqlElementType(elem))
	}
	null := func(typ, nullTyp string) goast.Expr {
		return nullableGoType(options, nullable, typ, nullTyp)
	}

	switch typeExprName(t) {
	case "int64":
		return null("int64", "sql.NullInt64")

	case "float64":
		return null("float64", "sql.NullFloat64")

	case "float32":
		return null("float32", "spanner.NullFloat32")

	case "bool":
		return null("bool", "sql.NullBool")

	case "string":
		return null("string", "sql.NullString")

	case "bytes":
		return goast.Type("[]byte")

	case "date":
		return null("civil.Date", "spanner.NullDate")

	case "timestamp":
		return null("time.Time", "sql.NullTime")

	case "numeric", "bignumeric":
		return null("big.Rat", "spanner.NullNumeric")

	case "json":
		return goast.Name("spanner.NullJSON")

	case "uuid":
		return null("uuid.UUID", "spanner.NullUUID")

	case "interval":
		return null("spanner.Interval", "spanner.NullInterval")

	default:
		return goast.Name("any")
	}
}

// googlesqlElementType is the type of an array's elements, as the driver
// decodes them: nullable whatever the schema says, in the spanner package's
// wrappers.
func googlesqlElementType(t *plugin.TypeExpr) goast.Expr {
	switch typeExprName(t) {
	case "int64":
		return goast.Name("spanner.NullInt64")
	case "float64":
		return goast.Name("spanner.NullFloat64")
	case "float32":
		return goast.Name("spanner.NullFloat32")
	case "bool":
		return goast.Name("spanner.NullBool")
	case "string":
		return goast.Name("spanner.NullString")
	case "bytes":
		return goast.Type("[]byte")
	case "date":
		return goast.Name("spanner.NullDate")
	case "timestamp":
		return goast.Name("spanner.NullTime")
	case "numeric", "bignumeric":
		return goast.Name("spanner.NullNumeric")
	case "json":
		return goast.Name("spanner.NullJSON")
	case "uuid":
		return goast.Name("spanner.NullUUID")
	case "interval":
		return goast.Name("spanner.NullInterval")
	default:
		return goast.Name("any")
	}
}
