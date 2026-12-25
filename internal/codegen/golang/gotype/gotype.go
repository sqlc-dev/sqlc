// Package gotype maps the types of a database's columns and parameters to Go.
//
// [ForColumn] and [ForParam] apply the overrides in the configuration, and
// leave the rest to the mapper of the engine, each in a file of its own.
package gotype

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/codegen/sdk"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// The engines, as the request names them.
const (
	engineClickHouse = "clickhouse"
	engineDuckDB     = "duckdb"
	engineGoogleSQL  = "googlesql"
	engineMSSQL      = "mssql"
	engineMySQL      = "mysql"
	enginePostgreSQL = "postgresql"
	engineSQLite     = "sqlite"
)

// UsesDriverTypes reports whether the engine is one whose mapper reads the
// type expression and draws types from its driver's packages. These engines
// generate code for database/sql only.
func UsesDriverTypes(engine string) bool {
	switch engine {
	case engineClickHouse, engineDuckDB, engineGoogleSQL, engineMSSQL:
		return true
	}
	return false
}

// ForColumn is the Go type of a column's value: what a query's row scans
// into, or what a table's model holds.
func ForColumn(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) goast.Expr {
	return valueType(req, options, col, false)
}

// ForParam is the Go type of a parameter's value: what is passed to the
// driver for it. It differs from ForColumn only where a driver reads a value
// through a type it will not accept as an argument.
func ForParam(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) goast.Expr {
	return valueType(req, options, col, true)
}

func valueType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column, param bool) goast.Expr {
	// Check if the column's type has been overridden
	for _, override := range options.Overrides {
		oride := override.ShimOverride

		if oride.GoType.TypeName == "" {
			continue
		}
		cname := col.Name
		if col.OriginalName != "" {
			cname = col.OriginalName
		}
		sameTable := override.Matches(col.Table, req.Catalog.DefaultSchema)
		if oride.Column != "" && sdk.MatchString(oride.ColumnName, cname) && sameTable {
			typ := goast.Type(oride.GoType.TypeName)
			if col.IsSqlcSlice {
				return goast.SliceOf(typ)
			}
			return typ
		}
	}
	typ, complete := innerType(req, options, col, param)
	if col.IsSqlcSlice {
		return goast.SliceOf(typ)
	}
	if col.IsArray && !complete {
		for range col.ArrayDims {
			typ = goast.SliceOf(typ)
		}
	}
	return typ
}

// innerType is the Go type of the column's value. The legacy mappers
// return the element type of an array column and leave the dimensions to
// valueType; the mappers that read the type expression render the whole type,
// arrays included, and say so with complete.
func innerType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column, param bool) (typ goast.Expr, complete bool) {
	// package overrides have a higher precedence
	for _, override := range options.Overrides {
		oride := override.ShimOverride
		if oride.GoType.TypeName == "" {
			continue
		}
		if override.MatchesColumn(col) {
			return goast.Type(oride.GoType.TypeName), false
		}
	}

	// TODO: Extend the engine interface to handle types
	switch req.Settings.Engine {
	case engineMySQL:
		return mysqlType(req, options, col), false
	case enginePostgreSQL:
		return postgresType(req, options, col), false
	case engineSQLite:
		return sqliteType(req, options, col), false
	case engineClickHouse:
		return clickhouseType(req, options, col, param), true
	case engineDuckDB:
		return duckdbType(req, options, col, param), true
	case engineGoogleSQL:
		return googlesqlType(req, options, col), true
	case engineMSSQL:
		return mssqlType(req, options, col), true
	default:
		return goast.Name("any"), false
	}
}
