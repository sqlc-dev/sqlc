package golang

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/gotype"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
)

// usesPqArrays reports whether the queries pass array values through
// pq.Array. That is how lib/pq reads and writes PostgreSQL arrays, so it
// holds for PostgreSQL under database/sql; pgx and the other engines'
// drivers scan a slice directly.
func usesPqArrays(engine string, driver opts.SQLDriver) bool {
	if gotype.UsesDriverTypes(engine) {
		return false
	}
	return !driver.IsPGX()
}

// validateSQLPackage rejects a sql_package the engine's generated code does
// not support. The engines whose mappers read the type expression target
// database/sql alone: their types are what those drivers scan into, and
// their named placeholders bind through sql.Named.
func validateSQLPackage(engine string, options *opts.Options) error {
	if !gotype.UsesDriverTypes(engine) {
		return nil
	}
	switch options.SqlPackage {
	case "", opts.SQLPackageStandard:
		return nil
	}
	return fmt.Errorf("invalid options: engine %q supports sql_package %q only, not %q", engine, opts.SQLPackageStandard, options.SqlPackage)
}
