package compiler

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

// coreResultCatalog dumps the core catalog into the legacy catalog shape a
// Result carries, so codegen sees the same table models either way a query
// set was analyzed. Tables and the enums and composite types the schema
// declared make the trip: codegen builds models of them, and reads none of
// the functions or operators the core catalog also holds.
func coreResultCatalog(c *core.Catalog, engine config.Engine, enums inlineEnums) (*catalog.Catalog, error) {
	cat := catalog.New("public")
	namespaces, err := c.Namespaces()
	if err != nil {
		return nil, err
	}
	inline, err := enums.types()
	if err != nil {
		return nil, err
	}
	for _, ns := range namespaces {
		schema := &catalog.Schema{Name: ns.Name}
		if ns.Name == cat.DefaultSchema {
			schema.Types = inline
		}
		if generatesDeclaredTypes(engine) {
			types, err := c.DeclaredTypes(ns.OID)
			if err != nil {
				return nil, err
			}
			for _, t := range types {
				if t.IsEnum {
					schema.Types = append(schema.Types, &catalog.Enum{Name: t.Name, Vals: t.Labels, Comment: t.Comment})
				} else {
					schema.Types = append(schema.Types, &catalog.CompositeType{Name: t.Name, Comment: t.Comment})
				}
			}
		}
		tables, err := c.TablesInNamespace(ns.OID)
		if err != nil {
			return nil, err
		}
		for _, table := range tables {
			cols, err := c.ClassCodegenColumns(table.OID)
			if err != nil {
				return nil, err
			}
			t := &catalog.Table{Rel: &ast.TableName{Schema: ns.Name, Name: table.Name}}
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
	return cat, nil
}

// generatesDeclaredTypes reports whether codegen has a use for the types an
// engine's schema declares. DuckDB declares enums too, but its columns are
// not mapped to them, so a model of one would go unused.
func generatesDeclaredTypes(engine config.Engine) bool {
	return engine == config.EnginePostgreSQL
}

// typeName splits the name of a type that is not in a default schema, which
// the core catalog qualifies, into its schema and its name.
func typeName(name string) ast.TypeName {
	if schema, bare, ok := strings.Cut(name, "."); ok {
		return ast.TypeName{Schema: schema, Name: bare}
	}
	return ast.TypeName{Name: name}
}

// inlineEnum is the enum codegen makes of a MySQL column declared ENUM or
// SET. MySQL gives such a type no name, so it is named after the column.
type inlineEnum struct {
	name   string
	labels []string
}

// inlineEnums holds the inline enums of a schema by the column that has them:
// the table column that declares one, and any view column that selects it.
type inlineEnums struct {
	byColumn map[columnKey]inlineEnum
	// order lists the enums as their tables and columns come.
	order []inlineEnum
}

type columnKey struct {
	schema, table, column string
}

func (e inlineEnums) of(schema, table, column string) (inlineEnum, bool) {
	enum, ok := e.byColumn[columnKey{schema, table, column}]
	return enum, ok
}

// apply points a query's column or parameter at the inline enum of the column
// it comes from. One that comes from an expression over the column is left
// with MySQL's own type, which codegen reads as a string.
func (e inlineEnums) apply(col *Column, source *core.ColumnSource) {
	if source == nil || !isInlineEnum(col.TypeExpr) {
		return
	}
	if enum, ok := e.of(source.Schema, source.Table, source.Column); ok {
		col.DataType = enum.name
	}
}

// types lists the enums for the catalog. Two columns can come to one name, as
// a column c of a_b and a column b_c of a do, which is only a problem when
// their values differ.
func (e inlineEnums) types() ([]catalog.Type, error) {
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

func isInlineEnum(t *core.TypeExpr) bool {
	return t != nil && (t.Name == "enum" || t.Name == "set") && len(t.Args) > 0
}

// findInlineEnums collects the inline enums of a MySQL schema. No other engine
// has them.
func findInlineEnums(c *core.Catalog, engine config.Engine) (inlineEnums, error) {
	enums := inlineEnums{byColumn: map[columnKey]inlineEnum{}}
	if engine != config.EngineMySQL {
		return enums, nil
	}
	namespaces, err := c.Namespaces()
	if err != nil {
		return enums, err
	}
	byAttribute := map[int64]inlineEnum{}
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
				if !isInlineEnum(t) {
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
				enum := inlineEnum{name: class.Name + "_" + col.Name}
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
