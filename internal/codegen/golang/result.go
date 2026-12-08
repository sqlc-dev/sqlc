package golang

import (
	"bufio"
	"fmt"
	"go/token"
	"sort"
	"strings"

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
				Name:      StructName(enumName, options),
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
					Name:  StructName(enumName+"_"+value, options),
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

func modelStructName(schema *plugin.Schema, table *plugin.Table, defaultSchema string, options *opts.Options) string {
	var tableName string
	if schema.Name == defaultSchema {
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
	return StructName(structName, options)
}

func queryConstantName(queryName string, options *opts.Options) string {
	if options.EmitExportedQueries {
		return sdk.Title(queryName)
	}
	return escape(sdk.LowerTitle(queryName))
}

func reserveSupportAndQueryNames(queries []*plugin.Query, options *opts.Options, used map[string]struct{}) {
	used["DBTX"] = struct{}{}
	used["Queries"] = struct{}{}
	used["New"] = struct{}{}
	if options.EmitPreparedQueries {
		used["Prepare"] = struct{}{}
	}
	if options.EmitInterface {
		used["Querier"] = struct{}{}
	}
	qpl := int(*options.QueryParameterLimit)
	for _, query := range queries {
		if query.Name == "" || query.Cmd == "" {
			continue
		}
		used[queryConstantName(query.Name, options)] = struct{}{}
		if len(query.Params) >= 1 && (qpl == 0 || len(query.Params) > qpl || query.Cmd == metadata.CmdCopyFrom) {
			used[query.Name+"Params"] = struct{}{}
		}
		if !(len(query.Columns) == 1 && query.Columns[0].EmbedTable == nil) && putOutColumns(query) {
			used[query.Name+"Row"] = struct{}{}
		}
	}
}

func reserveEnumNames(enums []Enum, options *opts.Options, used map[string]struct{}) {
	for _, e := range enums {
		used[e.Name] = struct{}{}
		used["Null"+e.Name] = struct{}{}
		for _, c := range e.Constants {
			used[c.Name] = struct{}{}
		}
		if options.EmitAllEnumValues {
			used["All"+e.Name+"Values"] = struct{}{}
		}
	}
}

func reserveImportNames(options *opts.Options, used map[string]struct{}) {
	for _, override := range options.Overrides {
		o := override.ShimOverride
		if o.GoType.BasicType || o.GoType.TypeName == "" {
			continue
		}
		if o.GoType.Package != "" && token.IsIdentifier(o.GoType.Package) {
			used[o.GoType.Package] = struct{}{}
		}
		typ := o.GoType.TypeName
		for strings.HasPrefix(typ, "[]") || strings.HasPrefix(typ, "*") {
			typ = strings.TrimPrefix(typ, "[]")
			typ = strings.TrimPrefix(typ, "*")
		}
		if pkg, _, ok := strings.Cut(typ, "."); ok && token.IsIdentifier(pkg) {
			used[pkg] = struct{}{}
		}
	}
	if options.ModelsAreExternal() {
		used[opts.ModelsImportAlias] = struct{}{}
	}
}

func buildStructs(req *plugin.GenerateRequest, options *opts.Options, enums []Enum) ([]Struct, map[duckdbTableColKey]duckdbTableColResolved) {
	var structs []Struct
	var extraStructs []Struct
	usedNames := make(map[string]struct{}, len(enums)*2)
	reserveEnumNames(enums, options, usedNames)
	reserveImportNames(options, usedNames)
	if !options.ModelsAreExternal() {
		reserveSupportAndQueryNames(req.Queries, options, usedNames)
	} else if options.EmitExportedQueries {
		for _, query := range req.Queries {
			if query.Name != "" && query.Cmd != "" {
				usedNames[queryConstantName(query.Name, options)] = struct{}{}
			}
		}
	}
	for _, schema := range req.Catalog.Schemas {
		if schema.Name == "pg_catalog" || schema.Name == "information_schema" {
			continue
		}
		for _, table := range schema.Tables {
			usedNames[modelStructName(schema, table, req.Catalog.DefaultSchema, options)] = struct{}{}
		}
	}
	reserve := makeNameReserver(usedNames)
	tableCols := map[duckdbTableColKey]duckdbTableColResolved{}

	for _, schema := range req.Catalog.Schemas {
		if schema.Name == "pg_catalog" || schema.Name == "information_schema" {
			continue
		}
		for _, table := range schema.Tables {
			s := Struct{
				Table:   &plugin.Identifier{Schema: schema.Name, Name: table.Rel.Name},
				Name:    modelStructName(schema, table, req.Catalog.DefaultSchema, options),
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
				scope := &duckdbStructScope{
					parentGoName:   s.Name,
					colOrFieldName: column.Name,
					isModel:        true,
					reserve:        reserve,
					emit:           func(st Struct) { extraStructs = append(extraStructs, st) },
				}
				typ := goTypeWithScope(req, options, column, scope)
				tableCols[duckdbTableColKey{schema: schema.Name, table: table.Rel.Name, column: column.Name}] = duckdbTableColResolved{
					goType:   typ,
					typeExpr: column.TypeExpr,
					notNull:  column.NotNull,
				}
				s.Fields = append(s.Fields, Field{
					Name:    StructName(column.Name, options),
					Type:    typ,
					Tags:    tags,
					Comment: column.Comment,
				})
			}
			structs = append(structs, s)
		}
	}
	structs = append(structs, extraStructs...)
	if len(structs) > 0 {
		sort.Slice(structs, func(i, j int) bool { return structs[i].Name < structs[j].Name })
	}
	return structs, tableCols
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
		if s.Table == nil {
			continue
		}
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

func buildQueries(req *plugin.GenerateRequest, options *opts.Options, enums []Enum, structs []Struct, tableCols map[duckdbTableColKey]duckdbTableColResolved) ([]Query, error) {
	models := buildModelTypeSet(enums, structs)
	qualifier := options.ModelsTypeQualifier()
	usedQueryNames := map[string]struct{}{}
	reserveEnumNames(enums, options, usedQueryNames)
	reserveImportNames(options, usedQueryNames)
	for _, s := range structs {
		usedQueryNames[s.Name] = struct{}{}
	}
	reserveSupportAndQueryNames(req.Queries, options, usedQueryNames)
	reserveQueryName := makeNameReserver(usedQueryNames)
	lookupScope := &duckdbStructScope{
		tableCols:     tableCols,
		defaultSchema: req.Catalog.DefaultSchema,
	}

	qs := make([]Query, 0, len(req.Queries))
	for _, query := range req.Queries {
		if query.Name == "" {
			continue
		}
		if query.Cmd == "" {
			continue
		}

		constantName := queryConstantName(query.Name, options)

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
		sqlpkg := parseDriver(options.SqlPackage)

		qpl := int(*options.QueryParameterLimit)

		namedArgs := placeholdersAreNamed(query.Params)

		if len(query.Params) == 1 && qpl != 0 {
			p := query.Params[0]
			gq.Arg = QueryValue{
				Name:           escape(paramName(p)),
				DBName:         p.Column.GetName(),
				ParamName:      p.Name,
				Typ:            qualifyType(goParamType(req, options, p.Column), models, qualifier),
				SQLDriver:      sqlpkg,
				Engine:         req.Settings.Engine,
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
			s, err := columnsToStruct(req, options, gq.MethodName+"Params", cols, false, models, qualifier, nil)
			if err != nil {
				return nil, err
			}
			gq.Arg = QueryValue{
				Emit:           true,
				Name:           "arg",
				Struct:         s,
				SQLDriver:      sqlpkg,
				Engine:         req.Settings.Engine,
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
			retName := escape(name)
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
			retScope := &duckdbStructScope{
				parentGoName:   gq.MethodName,
				colOrFieldName: name,
				tableCols:      tableCols,
				defaultSchema:  req.Catalog.DefaultSchema,
				reserve:        reserveQueryName,
				emit:           func(st Struct) { gq.ExtraStructs = append(gq.ExtraStructs, st) },
			}
			gq.Ret = QueryValue{
				Name:           retName,
				DBName:         name,
				Typ:            qualifyType(goTypeWithScope(req, options, c, retScope), models, qualifier),
				SQLDriver:      sqlpkg,
				Engine:         req.Settings.Engine,
				ModelQualifier: qualifier,
			}
		} else if putOutColumns(query) {
			var gs *Struct
			var emit bool

			for _, s := range structs {
				if s.Table == nil || len(s.Fields) != len(query.Columns) {
					continue
				}
				same := true
				for i, f := range s.Fields {
					c := query.Columns[i]
					sameName := f.Name == StructName(columnName(c, i), options)
					sameType := f.Type == goTypeWithScope(req, options, c, lookupScope)
					sameTable := sdk.SameTableName(c.Table, s.Table, req.Catalog.DefaultSchema)
					if !sameName || !sameType || !sameTable {
						same = false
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
				rowScope := &duckdbStructScope{
					parentGoName:  gq.MethodName,
					tableCols:     tableCols,
					defaultSchema: req.Catalog.DefaultSchema,
					reserve:       reserveQueryName,
					emit:          func(st Struct) { gq.ExtraStructs = append(gq.ExtraStructs, st) },
				}
				var err error
				gs, err = columnsToStruct(req, options, gq.MethodName+"Row", columns, true, models, qualifier, rowScope)
				if err != nil {
					return nil, err
				}
				emit = true
			}
			gq.Ret = QueryValue{
				Emit:           emit,
				Name:           "i",
				Struct:         gs,
				SQLDriver:      sqlpkg,
				Engine:         req.Settings.Engine,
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
func columnsToStruct(req *plugin.GenerateRequest, options *opts.Options, name string, columns []goColumn, useID bool, models modelTypeSet, qualifier string, rowScope *duckdbStructScope) (*Struct, error) {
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

		fieldName := StructName(colName, options)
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
				var colScope *duckdbStructScope
				if rowScope != nil {
					next := *rowScope
					next.colOrFieldName = colName
					colScope = &next
				}
				f.Type = qualifyType(goTypeWithScope(req, options, c.Column, colScope), models, qualifier)
			} else {
				f.Type = qualifyType(goParamType(req, options, c.Column), models, qualifier)
			}
		} else {
			f.Type = qualifyType(c.embed.modelType, models, qualifier)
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
		if len(seen[field.Name]) > 1 && field.Type == "any" {
			for _, j := range seen[field.Name] {
				if i == j {
					continue
				}
				otherField := gs.Fields[j]
				if otherField.Type != field.Type {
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
		if fieldType, found := fieldTypes[field.Name]; !found {
			fieldTypes[field.Name] = field.Type
		} else if field.Type != fieldType {
			return fmt.Errorf("named param %s has incompatible types: %s, %s", field.Name, field.Type, fieldType)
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
