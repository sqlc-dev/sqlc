package compiler

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

// coreResultCatalog dumps the core catalog into the legacy catalog shape a
// Result carries, so codegen sees the same table models either way a query
// set was analyzed. Tables and the enums and composite types the schema
// declared make the trip: codegen builds models of them, and reads none of
// the functions or operators the core catalog also holds.
func coreResultCatalog(c *core.Catalog, enums columnEnums) (*catalog.Catalog, error) {
	cat := catalog.New("public")
	namespaces, err := c.Namespaces()
	if err != nil {
		return nil, err
	}
	unqualified, err := enums.types()
	if err != nil {
		return nil, err
	}
	for _, ns := range namespaces {
		schema := &catalog.Schema{Name: ns.Name, Comment: ns.Comment}
		types, err := c.DeclaredTypes(ns.OID)
		if err != nil {
			return nil, err
		}
		var declared []catalog.Type
		for _, t := range types {
			if t.IsEnum {
				declared = append(declared, &catalog.Enum{Name: t.Name, Vals: t.Labels, Comment: t.Comment})
			} else {
				declared = append(declared, &catalog.CompositeType{Name: t.Name, Comment: t.Comment})
			}
		}
		// A type in the dialect's own default schema, DuckDB's main, is
		// known by its bare name, so codegen is to find it in the
		// catalog's default schema.
		if slices.Contains(c.DefaultNamespaces(), ns.Name) {
			unqualified = append(unqualified, declared...)
		} else {
			schema.Types = append(schema.Types, declared...)
		}
		classes, err := c.ClassesInNamespace(ns.OID)
		if err != nil {
			return nil, err
		}
		for _, table := range classes {
			// Nobody asked for a model of each of the dialect's system views.
			if table.Builtin && table.Kind == "v" {
				continue
			}
			cols, err := c.ClassCodegenColumns(table.OID)
			if err != nil {
				return nil, err
			}
			t := &catalog.Table{
				Rel:     &ast.TableName{Schema: ns.Name, Name: table.Name},
				Comment: table.Comment,
			}
			for _, col := range cols {
				// Codegen reads a data type and an array flag, and renders
				// a "[]" per dimension, so an array of arrays of integers
				// is the type integer with two dimensions.
				expr, err := c.TypeExprOf(col.TypeOID)
				if err != nil {
					return nil, err
				}
				inner := expr.Innermost()
				column := &catalog.Column{
					Name:       col.Name,
					Type:       typeName(strings.TrimSuffix(inner.Name, " unsigned")),
					IsNotNull:  col.NotNull,
					IsArray:    expr.IsArray(),
					ArrayDims:  expr.ArrayDims(),
					IsUnsigned: strings.HasSuffix(inner.Name, " unsigned"),
					// The expression says whether a value may be null the
					// way a query's result column does, from the column's
					// constraint.
					TypeExpr: expr.WithNullable(!col.NotNull),
					Comment:  col.Comment,
				}
				if enum, ok := enums.of(ns.Name, table.Name, col.Name); ok {
					column.Type = ast.TypeName{Name: enum.name}
				}
				if len(inner.Args) > 0 && inner.Args[0].Int != nil {
					l := int(*inner.Args[0].Int)
					column.Length = &l
				}
				t.Columns = append(t.Columns, column)
			}
			schema.Tables = append(schema.Tables, t)
		}
		cat.Schemas = append(cat.Schemas, schema)
	}
	for _, schema := range cat.Schemas {
		if schema.Name == cat.DefaultSchema {
			schema.Types = append(schema.Types, unqualified...)
			break
		}
	}
	return cat, nil
}

// typeName splits the name of a type that is not in a default schema, which
// the core catalog qualifies, into its schema and its name.
func typeName(name string) ast.TypeName {
	if schema, bare, ok := strings.Cut(name, "."); ok {
		return ast.TypeName{Schema: schema, Name: bare}
	}
	return ast.TypeName{Name: name}
}

// columnEnum is the enum codegen makes of a column that lists the values it
// takes in its own type, as MySQL's ENUM('a', 'b') does, or of a list of such
// a type. The type has no name, so the enum is named after the column.
type columnEnum struct {
	name   string
	labels []string
}

// columnEnums holds the column enums of a schema by the column that has them:
// the table column that declares one, and any view column that selects it.
type columnEnums struct {
	// families names the dialect's types that list their values.
	families []string
	byColumn map[columnKey]columnEnum
	// order lists the enums as their tables and columns come.
	order []columnEnum
}

type columnKey struct {
	schema, table, column string
}

func (e columnEnums) of(schema, table, column string) (columnEnum, bool) {
	enum, ok := e.byColumn[columnKey{schema, table, column}]
	return enum, ok
}

// apply points a query's column or parameter at the column enum of the column
// it comes from. One that comes from an expression over the column is left
// with the engine's own type, which codegen reads as a string.
func (e columnEnums) apply(col *Column, source *core.ColumnSource) {
	if source == nil || !e.declares(col.TypeExpr.Innermost()) {
		return
	}
	if enum, ok := e.of(source.Schema, source.Table, source.Column); ok {
		col.DataType = enum.name
	}
}

// types lists the enums for the catalog. Two columns can come to one name, as
// a column c of a_b and a column b_c of a do, which is only a problem when
// their values differ.
func (e columnEnums) types() ([]catalog.Type, error) {
	var out []catalog.Type
	seen := map[string][]string{}
	for _, enum := range e.order {
		if labels, ok := seen[enum.name]; ok {
			if !slices.Equal(labels, enum.labels) {
				return nil, fmt.Errorf("two columns with different values both need an enum named %q", enum.name)
			}
			continue
		}
		seen[enum.name] = enum.labels
		out = append(out, &catalog.Enum{Name: enum.name, Vals: enum.labels})
	}
	return out, nil
}

// declares reports whether a type lists the values of an enum.
func (e columnEnums) declares(t *core.TypeExpr) bool {
	return t != nil && slices.Contains(e.families, strings.ToLower(t.Name)) && len(t.Args) > 0
}

// findColumnEnums collects the column enums of a schema, in a dialect that
// has them.
func findColumnEnums(c *core.Catalog) (columnEnums, error) {
	enums := columnEnums{byColumn: map[columnKey]columnEnum{}}
	var err error
	if enums.families, err = c.EnumFamilies(); err != nil || len(enums.families) == 0 {
		return enums, err
	}
	namespaces, err := c.Namespaces()
	if err != nil {
		return enums, err
	}
	byAttribute := map[int64]columnEnum{}
	selected := map[columnKey]int64{}
	for _, ns := range namespaces {
		classes, err := c.ClassesInNamespace(ns.OID)
		if err != nil {
			return enums, err
		}
		for _, class := range classes {
			cols, err := c.ClassColumns(class.OID)
			if err != nil {
				return enums, err
			}
			for _, col := range cols {
				t, err := c.TypeExprOf(col.TypeOID)
				if err != nil {
					return enums, err
				}
				if t = t.Innermost(); !enums.declares(t) {
					continue
				}
				key := columnKey{ns.Name, class.Name, col.Name}
				// A view declares nothing of its own, and neither do the
				// system views the dialect lists.
				if class.Kind != "r" {
					if col.SourceOID != 0 {
						selected[key] = col.SourceOID
					}
					continue
				}
				enum := columnEnum{name: class.Name + "_" + col.Name}
				for _, arg := range t.Args {
					if arg.String != nil {
						enum.labels = append(enum.labels, *arg.String)
					}
				}
				enums.byColumn[key] = enum
				enums.order = append(enums.order, enum)
				byAttribute[col.AttOID] = enum
			}
		}
	}
	for key, source := range selected {
		if enum, ok := byAttribute[source]; ok {
			enums.byColumn[key] = enum
		}
	}
	return enums, nil
}
