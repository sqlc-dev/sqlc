package golang

import (
	"bufio"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/gotype"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/codegen/sdk"
	"github.com/sqlc-dev/sqlc/internal/inflection"
	"github.com/sqlc-dev/sqlc/internal/metadata"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

func buildEnums(req *plugin.GenerateRequest, options *opts.Options) []Enum {
	var enums []Enum
	for _, schema := range req.Catalog.Schemas {
		if schema.Name == "pg_catalog" || schema.Name == "information_schema" {
			continue
		}
		for _, enum := range schema.Enums {
			var enumName string
			if schema.Name == req.Catalog.DefaultSchema {
				enumName = enum.Name
			} else {
				enumName = schema.Name + "_" + enum.Name
			}

			e := Enum{
				Name:      gotype.StructName(enumName, options),
				Comment:   enum.Comment,
				NameTags:  map[string]string{},
				ValidTags: map[string]string{},
			}
			if options.EmitJsonTags {
				e.NameTags["json"] = JSONTagName(enumName, options)
				e.ValidTags["json"] = JSONTagName("valid", options)
			}

			seen := make(map[string]struct{}, len(enum.Vals))
			for i, v := range enum.Vals {
				value := EnumReplace(v)
				if _, found := seen[value]; found || value == "" {
					value = fmt.Sprintf("value_%d", i)
				}
				e.Constants = append(e.Constants, Constant{
					Name:  gotype.StructName(enumName+"_"+value, options),
					Value: v,
					Type:  e.Name,
				})
				seen[value] = struct{}{}
			}
			enums = append(enums, e)
		}
	}
	if len(enums) > 0 {
		sort.Slice(enums, func(i, j int) bool { return enums[i].Name < enums[j].Name })
	}
	return enums
}

func buildStructs(req *plugin.GenerateRequest, options *opts.Options) []Struct {
	var structs []Struct
	for _, schema := range req.Catalog.Schemas {
		if schema.Name == "pg_catalog" || schema.Name == "information_schema" {
			continue
		}
		for _, table := range schema.Tables {
			var tableName string
			if schema.Name == req.Catalog.DefaultSchema {
				tableName = table.Rel.Name
			} else {
				tableName = schema.Name + "_" + table.Rel.Name
			}
			structName := tableName
			if !options.EmitExactTableNames {
				structName = inflection.Singular(inflection.SingularParams{
					Name:       structName,
					Exclusions: options.InflectionExcludeTableNames,
				})
			}
			s := Struct{
				Table:   &plugin.Identifier{Schema: schema.Name, Name: table.Rel.Name},
				Name:    gotype.StructName(structName, options),
				Comment: table.Comment,
				IsModel: true,
			}
			for _, column := range table.Columns {
				tags := map[string]string{}
				if options.EmitDbTags {
					tags["db"] = column.Name
				}
				if options.EmitJsonTags {
					tags["json"] = JSONTagName(column.Name, options)
				}
				addExtraGoStructTags(tags, req, options, column)
				s.Fields = append(s.Fields, Field{
					Name:    gotype.StructName(column.Name, options),
					Type:    gotype.ForColumn(req, options, column),
					Tags:    tags,
					Comment: column.Comment,
				})
			}
			structs = append(structs, s)
		}
	}
	if len(structs) > 0 {
		sort.Slice(structs, func(i, j int) bool { return structs[i].Name < structs[j].Name })
	}
	return structs
}

type goColumn struct {
	id int
	*plugin.Column
	embed *goEmbed
	// paramName is the name of the placeholder a parameter is bound by,
	// when the query names it.
	paramName string
}

type goEmbed struct {
	modelType string
	modelName string
	fields    []Field
}

// look through all the structs and attempt to find a matching one to embed
// We need the name of the struct and its field names.
func newGoEmbed(embed *plugin.Identifier, structs []Struct, defaultSchema string) *goEmbed {
	if embed == nil {
		return nil
	}

	for _, s := range structs {
		embedSchema := defaultSchema
		if embed.Schema != "" {
			embedSchema = embed.Schema
		}

		// compare the other attributes
		if embed.Catalog != s.Table.Catalog || embed.Name != s.Table.Name || embedSchema != s.Table.Schema {
			continue
		}

		fields := make([]Field, len(s.Fields))
		copy(fields, s.Fields)

		return &goEmbed{
			modelType: s.Name,
			modelName: s.Name,
			fields:    fields,
		}
	}

	return nil
}

func columnName(c *plugin.Column, pos int) string {
	if c.Name != "" {
		return c.Name
	}
	return fmt.Sprintf("column_%d", pos+1)
}

// varName is the Go variable a single column is scanned into. A name that is
// already an identifier is kept as is. An engine can name an expression by its
// text, as ClickHouse does with sum(value), so each run of characters an
// identifier can't hold becomes one underscore: sum_value.
func varName(name string, pos int) string {
	invalid := func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	if strings.ContainsFunc(name, invalid) {
		name = strings.Trim(strings.Join(strings.FieldsFunc(name, invalid), "_"), "_")
	}
	// The blank identifier can't be read back.
	if name == "" || name == "_" {
		return fmt.Sprintf("column_%d", pos+1)
	}
	if r, _ := utf8.DecodeRuneInString(name); unicode.IsDigit(r) {
		return "_" + name
	}
	return name
}

func paramName(p *plugin.Parameter) string {
	if p.Column.Name != "" {
		return argName(p.Column.Name)
	}
	return fmt.Sprintf("dollar_%d", p.Number)
}

func argName(name string) string {
	var out strings.Builder
	for i, p := range strings.Split(name, "_") {
		if i == 0 {
			out.WriteString(strings.ToLower(p))
		} else if p == "id" {
			out.WriteString("ID")
		} else {
			out.WriteString(strings.Title(p))
		}
	}
	return out.String()
}

func buildQueries(req *plugin.GenerateRequest, options *opts.Options, enums []Enum, structs []Struct) ([]Query, error) {
	models := buildModelTypeSet(enums, structs)
	qualifier := options.ModelsTypeQualifier()
	qs := make([]Query, 0, len(req.Queries))
	for _, query := range req.Queries {
		if query.Name == "" {
			continue
		}
		if query.Cmd == "" {
			continue
		}

		var constantName string
		if options.EmitExportedQueries {
			constantName = sdk.Title(query.Name)
		} else {
			constantName = escape(sdk.LowerTitle(query.Name))
		}

		comments := query.Comments
		if options.EmitSqlAsComment {
			if len(comments) == 0 {
				comments = append(comments, query.Name)
			}
			comments = append(comments, " ")
			scanner := bufio.NewScanner(strings.NewReader(query.Text))
			for scanner.Scan() {
				line := scanner.Text()
				comments = append(comments, "  "+line)
			}
			if err := scanner.Err(); err != nil {
				return nil, err
			}
		}

		gq := Query{
			Cmd:          query.Cmd,
			ConstantName: constantName,
			FieldName:    sdk.LowerTitle(query.Name) + "Stmt",
			MethodName:   query.Name,
			SourceName:   query.Filename,
			SQL:          query.Text,
			Comments:     comments,
			Table:        query.InsertIntoTable,
		}
		sqlpkg := opts.ParseDriver(options.SqlPackage)

		qpl := int(*options.QueryParameterLimit)

		namedArgs := placeholdersAreNamed(query.Params)

		if len(query.Params) == 1 && qpl != 0 {
			p := query.Params[0]
			gq.Arg = QueryValue{
				Name:           escape(paramName(p)),
				DBName:         p.Column.GetName(),
				ParamName:      p.Name,
				Typ:            qualifyType(gotype.ForParam(req, options, p.Column), models, qualifier),
				PqArrays:       usesPqArrays(req.Settings.Engine, sqlpkg),
				NamedArgs:      namedArgs,
				ModelQualifier: qualifier,
				Column:         p.Column,
			}
		} else if len(query.Params) >= 1 {
			var cols []goColumn
			for _, p := range query.Params {
				cols = append(cols, goColumn{
					id:        int(p.Number),
					Column:    p.Column,
					paramName: p.Name,
				})
			}
			s, err := columnsToStruct(req, options, gq.MethodName+"Params", cols, false, models, qualifier)
			if err != nil {
				return nil, err
			}
			gq.Arg = QueryValue{
				Emit:           true,
				Name:           "arg",
				Struct:         s,
				PqArrays:       usesPqArrays(req.Settings.Engine, sqlpkg),
				NamedArgs:      namedArgs,
				EmitPointer:    options.EmitParamsStructPointers,
				ModelQualifier: qualifier,
			}

			// if query params is 2, and query params limit is 4 AND this is a copyfrom, we still want to emit the query's model
			// otherwise we end up with a copyfrom using a struct without the struct definition
			if len(query.Params) <= qpl && query.Cmd != ":copyfrom" {
				gq.Arg.Emit = false
			}
		}

		if len(query.Columns) == 1 && query.Columns[0].EmbedTable == nil {
			c := query.Columns[0]
			name := columnName(c, 0)
			name = strings.Replace(name, "$", "_", -1)
			retName := escape(varName(name, 0))
			// For :one queries the scan destination lives in the same scope as
			// the query parameters, so reusing a parameter's name would cause
			// Scan to overwrite the input and leak it back to the caller on
			// sql.ErrNoRows (see sqlc-dev/sqlc#4354). Rename the return
			// variable when it would collide.
			if query.Cmd == metadata.CmdOne {
				argNames := map[string]struct{}{}
				for _, p := range gq.Arg.Pairs() {
					argNames[p.Name] = struct{}{}
				}
				for {
					if _, conflict := argNames[retName]; !conflict {
						break
					}
					retName += "_2"
				}
			}
			gq.Ret = QueryValue{
				Name:           retName,
				DBName:         name,
				Typ:            qualifyType(gotype.ForColumn(req, options, c), models, qualifier),
				PqArrays:       usesPqArrays(req.Settings.Engine, sqlpkg),
				ModelQualifier: qualifier,
			}
		} else if putOutColumns(query) {
			var gs *Struct
			var emit bool

			for _, s := range structs {
				if len(s.Fields) != len(query.Columns) {
					continue
				}
				same := true
				for i, f := range s.Fields {
					c := query.Columns[i]
					// Check the type last: it is the only part that is slow to work out.
					if f.Name != gotype.StructName(columnName(c, i), options) ||
						!sdk.SameTableName(c.Table, s.Table, req.Catalog.DefaultSchema) ||
						!goast.Equal(f.Type, gotype.ForColumn(req, options, c)) {
						same = false
						break
					}
				}
				if same {
					gs = &s
					break
				}
			}

			if gs == nil {
				var columns []goColumn
				for i, c := range query.Columns {
					columns = append(columns, goColumn{
						id:     i,
						Column: c,
						embed:  newGoEmbed(c.EmbedTable, structs, req.Catalog.DefaultSchema),
					})
				}
				var err error
				gs, err = columnsToStruct(req, options, gq.MethodName+"Row", columns, true, models, qualifier)
				if err != nil {
					return nil, err
				}
				emit = true
			}
			gq.Ret = QueryValue{
				Emit:           emit,
				Name:           "i",
				Struct:         gs,
				PqArrays:       usesPqArrays(req.Settings.Engine, sqlpkg),
				EmitPointer:    options.EmitResultStructPointers,
				ModelQualifier: qualifier,
			}
		}

		qs = append(qs, gq)
	}
	sort.Slice(qs, func(i, j int) bool { return qs[i].MethodName < qs[j].MethodName })
	return qs, nil
}

var cmdReturnsData = map[string]struct{}{
	metadata.CmdBatchMany: {},
	metadata.CmdBatchOne:  {},
	metadata.CmdMany:      {},
	metadata.CmdOne:       {},
}

func putOutColumns(query *plugin.Query) bool {
	_, found := cmdReturnsData[query.Cmd]
	return found
}

// It's possible that this method will generate duplicate JSON tag values
//
//	Columns: count, count,   count_2
//	 Fields: Count, Count_2, Count2
//
// JSON tags: count, count_2, count_2
//
// This is unlikely to happen, so don't fix it yet
func columnsToStruct(req *plugin.GenerateRequest, options *opts.Options, name string, columns []goColumn, useID bool, models modelTypeSet, qualifier string) (*Struct, error) {
	gs := Struct{
		Name: name,
	}
	seen := map[string][]int{}
	suffixes := map[int]int{}
	for i, c := range columns {
		colName := columnName(c.Column, i)
		tagName := colName

		// override col/tag with expected model name
		if c.embed != nil {
			colName = c.embed.modelName
			tagName = SetCaseStyle(colName, "snake")
		}

		fieldName := gotype.StructName(colName, options)
		baseFieldName := fieldName
		// Track suffixes by the ID of the column, so that columns referring to the same numbered parameter can be
		// reused.
		suffix := 0
		if o, ok := suffixes[c.id]; ok && useID {
			suffix = o
		} else if v := len(seen[fieldName]); v > 0 && !c.IsNamedParam {
			suffix = v + 1
		}
		suffixes[c.id] = suffix
		if suffix > 0 {
			tagName = fmt.Sprintf("%s_%d", tagName, suffix)
			fieldName = fmt.Sprintf("%s_%d", fieldName, suffix)
		}
		tags := map[string]string{}
		if options.EmitDbTags {
			tags["db"] = tagName
		}
		if options.EmitJsonTags {
			tags["json"] = JSONTagName(tagName, options)
		}
		addExtraGoStructTags(tags, req, options, c.Column)
		f := Field{
			Name:      fieldName,
			DBName:    colName,
			ParamName: c.paramName,
			Tags:      tags,
			Column:    c.Column,
		}
		if c.embed == nil {
			// A row struct is scanned into, a params struct is passed as
			// arguments, and a driver can want different types for the two.
			if useID {
				f.Type = qualifyType(gotype.ForColumn(req, options, c.Column), models, qualifier)
			} else {
				f.Type = qualifyType(gotype.ForParam(req, options, c.Column), models, qualifier)
			}
		} else {
			f.Type = qualifyType(goast.NewIdent(c.embed.modelType), models, qualifier)
			f.EmbedFields = c.embed.fields
		}

		gs.Fields = append(gs.Fields, f)
		if _, found := seen[baseFieldName]; !found {
			seen[baseFieldName] = []int{i}
		} else {
			seen[baseFieldName] = append(seen[baseFieldName], i)
		}
	}

	// If a field does not have a known type, but another
	// field with the same name has a known type, assign
	// the known type to the field without a known type
	for i, field := range gs.Fields {
		if len(seen[field.Name]) > 1 && goast.String(field.Type) == "any" {
			for _, j := range seen[field.Name] {
				if i == j {
					continue
				}
				otherField := gs.Fields[j]
				if !goast.Equal(otherField.Type, field.Type) {
					field.Type = otherField.Type
				}
				gs.Fields[i] = field
			}
		}
	}

	err := checkIncompatibleFieldTypes(gs.Fields)
	if err != nil {
		return nil, err
	}

	return &gs, nil
}

func checkIncompatibleFieldTypes(fields []Field) error {
	fieldTypes := map[string]string{}
	for _, field := range fields {
		typ := goast.String(field.Type)
		if fieldType, found := fieldTypes[field.Name]; !found {
			fieldTypes[field.Name] = typ
		} else if typ != fieldType {
			return fmt.Errorf("named param %s has incompatible types: %s, %s", field.Name, typ, fieldType)
		}
	}
	return nil
}

// placeholdersAreNamed reports whether every parameter of a query is bound
// by name: the compiler passes the name a placeholder carries, SQL
// Server's and Spanner's @name and ClickHouse's {name:Type}, which their
// drivers take as sql.Named. A query written with ? is bound by position,
// so nothing is named unless every parameter is.
func placeholdersAreNamed(params []*plugin.Parameter) bool {
	if len(params) == 0 {
		return false
	}
	for _, p := range params {
		if p.Name == "" {
			return false
		}
	}
	return true
}
