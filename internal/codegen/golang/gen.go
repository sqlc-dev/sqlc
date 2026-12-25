package golang

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/metadata"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// generator builds the syntax tree of each generated file. It holds what the
// files have in common; the methods that build them are in the emit_*.go
// files.
type generator struct {
	Options     *opts.Options
	SQLDriver   opts.SQLDriver
	Enums       []Enum
	Structs     []Struct
	Queries     []Query
	SqlcVersion string

	UsesCopyFrom bool
	UsesBatch    bool
}

func Generate(ctx context.Context, req *plugin.GenerateRequest) (*plugin.GenerateResponse, error) {
	options, err := opts.Parse(req)
	if err != nil {
		return nil, err
	}

	if err := opts.ValidateOpts(options); err != nil {
		return nil, err
	}
	if err := validateSQLPackage(req.Settings.Engine, options); err != nil {
		return nil, err
	}

	enums := buildEnums(req, options)
	structs := buildStructs(req, options)
	queries, err := buildQueries(req, options, enums, structs)
	if err != nil {
		return nil, err
	}

	if options.OmitUnusedStructs {
		enums, structs = filterUnusedStructs(enums, structs, queries, options.ModelsTypeQualifier())
	}

	if err := validate(options, enums, structs, queries); err != nil {
		return nil, err
	}

	return generate(req, options, enums, structs, queries)
}

func validate(options *opts.Options, enums []Enum, structs []Struct, queries []Query) error {
	enumNames := make(map[string]struct{})
	for _, enum := range enums {
		enumNames[enum.Name] = struct{}{}
		enumNames["Null"+enum.Name] = struct{}{}
	}
	structNames := make(map[string]struct{})
	for _, struckt := range structs {
		if _, ok := enumNames[struckt.Name]; ok {
			return fmt.Errorf("struct name conflicts with enum name: %s", struckt.Name)
		}
		structNames[struckt.Name] = struct{}{}
	}
	if !options.EmitExportedQueries {
		return nil
	}
	for _, query := range queries {
		if _, ok := enumNames[query.ConstantName]; ok {
			return fmt.Errorf("query constant name conflicts with enum name: %s", query.ConstantName)
		}
		if _, ok := structNames[query.ConstantName]; ok {
			return fmt.Errorf("query constant name conflicts with struct name: %s", query.ConstantName)
		}
	}
	return nil
}

func generate(req *plugin.GenerateRequest, options *opts.Options, enums []Enum, structs []Struct, queries []Query) (*plugin.GenerateResponse, error) {
	i := &importer{
		Options: options,
		Engine:  req.Settings.Engine,
		Queries: queries,
		Enums:   enums,
		Structs: structs,
	}

	g := &generator{
		Options:      options,
		SQLDriver:    opts.ParseDriver(options.SqlPackage),
		Enums:        enums,
		Structs:      structs,
		SqlcVersion:  req.SqlcVersion,
		UsesCopyFrom: usesCopyFrom(queries),
		UsesBatch:    usesBatch(queries),
	}

	if g.UsesCopyFrom && !g.SQLDriver.IsPGX() && options.SqlDriver != opts.SQLDriverGoSQLDriverMySQL {
		return nil, errors.New(":copyfrom is only supported by pgx and github.com/go-sql-driver/mysql")
	}

	if g.UsesCopyFrom && options.SqlDriver == opts.SQLDriverGoSQLDriverMySQL {
		if err := checkNoTimesForMySQLCopyFrom(queries); err != nil {
			return nil, err
		}
		g.SQLDriver = opts.SQLDriverGoSQLDriverMySQL
	}

	if g.UsesBatch && !g.SQLDriver.IsPGX() {
		return nil, errors.New(":batch* commands are only supported by pgx")
	}

	output := map[string]string{}

	execute := func(name, suffix string, build func(name string) *goast.File) error {
		imports := i.Imports(name)
		g.Queries = replaceConflictedArg(imports, queries)

		file := build(name)
		file.Imports = importGroups(imports)
		code, err := goast.Format(file)
		if err != nil {
			fmt.Println(string(code))
			return fmt.Errorf("source error: %w", err)
		}

		name += suffix
		if !strings.HasSuffix(name, ".go") {
			name += ".go"
		}
		output[name] = string(code)
		return nil
	}

	dbFileName := "db.go"
	if options.OutputDbFileName != "" {
		dbFileName = options.OutputDbFileName
	}
	modelsFileName := "models.go"
	if options.OutputModelsFileName != "" {
		modelsFileName = options.OutputModelsFileName
	}
	querierFileName := "querier.go"
	if options.OutputQuerierFileName != "" {
		querierFileName = options.OutputQuerierFileName
	}
	copyfromFileName := "copyfrom.go"
	if options.OutputCopyfromFileName != "" {
		copyfromFileName = options.OutputCopyfromFileName
	}

	batchFileName := "batch.go"
	if options.OutputBatchFileName != "" {
		batchFileName = options.OutputBatchFileName
	}

	if err := execute(dbFileName, "", g.dbFile); err != nil {
		return nil, err
	}
	if options.ModelsEmitEnabled() {
		if err := execute(modelsFileName, "", g.modelsFile); err != nil {
			return nil, err
		}
	}
	if options.EmitInterface {
		if err := execute(querierFileName, "", g.querierFile); err != nil {
			return nil, err
		}
	}
	if g.UsesCopyFrom {
		if err := execute(copyfromFileName, "", g.copyfromFile); err != nil {
			return nil, err
		}
	}
	if g.UsesBatch {
		if err := execute(batchFileName, "", g.batchFile); err != nil {
			return nil, err
		}
	}

	files := map[string]struct{}{}
	for _, gq := range queries {
		files[gq.SourceName] = struct{}{}
	}

	for source := range files {
		if err := execute(source, options.OutputFilesSuffix, g.queryFile); err != nil {
			return nil, err
		}
	}
	resp := plugin.GenerateResponse{}

	for filename, code := range output {
		resp.Files = append(resp.Files, &plugin.File{
			Name:     filename,
			Contents: []byte(code),
		})
	}

	return &resp, nil
}

func usesCopyFrom(queries []Query) bool {
	for _, q := range queries {
		if q.Cmd == metadata.CmdCopyFrom {
			return true
		}
	}
	return false
}

func usesBatch(queries []Query) bool {
	for _, q := range queries {
		if slices.Contains([]string{metadata.CmdBatchExec, metadata.CmdBatchMany, metadata.CmdBatchOne}, q.Cmd) {
			return true
		}
	}
	return false
}

func checkNoTimesForMySQLCopyFrom(queries []Query) error {
	for _, q := range queries {
		if q.Cmd != metadata.CmdCopyFrom {
			continue
		}
		for _, f := range q.Arg.CopyFromMySQLFields() {
			if goast.String(f.Type) == "time.Time" {
				return fmt.Errorf("values with a timezone are not yet supported")
			}
		}
	}
	return nil
}

func filterUnusedStructs(enums []Enum, structs []Struct, queries []Query, qualifier string) ([]Enum, []Struct) {
	keepTypes := make(map[string]struct{})

	var keep func(t goast.Expr)
	keep = func(t goast.Expr) {
		keepTypes[goast.String(t)] = struct{}{}
		// Also store the bare type name so that lookups against
		// bare struct/enum names match even when types have been
		// qualified with the models package prefix (e.g. "model.User").
		keepTypes[goast.String(stripQualifier(t, qualifier))] = struct{}{}
		// A type is also used by a slice or a pointer of it, and by a generic
		// type it is an argument of, as in duckdb.Composite[[]Mood].
		switch t := t.(type) {
		case *goast.ArrayType:
			keep(t.Elem)
		case *goast.StarExpr:
			keep(t.X)
		case *goast.IndexExpr:
			for _, arg := range t.Indices {
				keep(arg)
			}
		}
	}

	for _, query := range queries {
		if !query.Arg.isEmpty() {
			keep(query.Arg.Type())
			if query.Arg.IsStruct() {
				for _, field := range query.Arg.Struct.Fields {
					keep(field.Type)
				}
			}
		}
		if query.hasRetType() {
			keep(query.Ret.Type())
			if query.Ret.IsStruct() {
				for _, field := range query.Ret.Struct.Fields {
					if slice, ok := field.Type.(*goast.ArrayType); ok && slice.Len == nil {
						keep(slice.Elem)
					} else {
						keep(field.Type)
					}
					for _, embedField := range field.EmbedFields {
						keep(embedField.Type)
					}
				}
			}
		}
	}

	keepEnums := make([]Enum, 0, len(enums))
	for _, enum := range enums {
		_, keep := keepTypes[enum.Name]
		_, keepNull := keepTypes["Null"+enum.Name]
		_, keepPointer := keepTypes[goast.String(goast.Ptr(goast.NewIdent(enum.Name)))]
		if keep || keepNull || keepPointer {
			keepEnums = append(keepEnums, enum)
		}
	}

	keepStructs := make([]Struct, 0, len(structs))
	for _, st := range structs {
		if _, ok := keepTypes[st.Name]; ok {
			keepStructs = append(keepStructs, st)
		}
	}

	return keepEnums, keepStructs
}
