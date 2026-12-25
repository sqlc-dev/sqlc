package golang

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/metadata"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

type QueryValue struct {
	Emit        bool
	EmitPointer bool
	Name        string
	DBName      string // The name of the field in the database. Only set if Struct==nil.
	ParamName   string // The name of the placeholder a parameter is bound by, when the query names it. Only set if Struct==nil.
	Struct      *Struct
	Typ         goast.Expr

	// PqArrays is set when the driver needs pq.Array to read and write slices.
	PqArrays bool

	// NamedArgs is set when the query's placeholders name their parameters,
	// as SQL Server's and Spanner's @name and ClickHouse's {name:Type} do,
	// so each argument is passed as sql.Named with that name.
	NamedArgs bool

	// ModelQualifier is the package that references to model types name when
	// the models file lives in a different Go package. Empty otherwise.
	ModelQualifier string

	// Column is kept so late in the generation process around to differentiate
	// between mysql slices and pg arrays
	Column *plugin.Column
}

func (v QueryValue) EmitStruct() bool {
	return v.Emit
}

func (v QueryValue) IsStruct() bool {
	return v.Struct != nil
}

func (v QueryValue) IsPointer() bool {
	return v.EmitPointer && v.Struct != nil
}

func (v QueryValue) isEmpty() bool {
	return v.Typ == nil && v.Name == "" && v.Struct == nil
}

type Argument struct {
	Name string
	Type goast.Expr
}

func (v QueryValue) Pair() string {
	var out []string
	for _, arg := range v.Pairs() {
		out = append(out, arg.Name+" "+goast.String(arg.Type))
	}
	return strings.Join(out, ",")
}

// Return the argument name and type for query methods. Should only be used in
// the context of method arguments.
func (v QueryValue) Pairs() []Argument {
	if v.isEmpty() {
		return nil
	}
	if !v.EmitStruct() && v.IsStruct() {
		var out []Argument
		for _, f := range v.Struct.Fields {
			out = append(out, Argument{
				Name: escape(toLowerCase(f.Name)),
				Type: f.Type,
			})
		}
		return out
	}
	return []Argument{
		{
			Name: escape(v.Name),
			Type: v.DefineType(),
		},
	}
}

// methodParams returns the value as the parameters of a query method.
func (v QueryValue) methodParams() []*goast.Param {
	var out []*goast.Param
	for _, arg := range v.Pairs() {
		out = append(out, goast.NewParam(arg.Name, arg.Type))
	}
	return out
}

// sliceParams returns a slice of the value as the parameter of a query
// method that takes many of them, as :copyfrom and :batch* do.
func (v QueryValue) sliceParams() []*goast.Param {
	if v.isEmpty() {
		return nil
	}
	return []*goast.Param{goast.NewParam(v.Name, goast.SliceOf(v.DefineType()))}
}

func (v QueryValue) Type() goast.Expr {
	if v.Typ != nil {
		return v.Typ
	}
	if v.Struct != nil {
		// Model structs (table-derived) live in the models file. When that
		// file is generated into a different Go package, references from
		// query files must be qualified. Synthetic structs (Params/Row)
		// are defined in the same query file as their use, so they stay
		// bare.
		if v.Struct.IsModel && v.ModelQualifier != "" {
			return goast.Select(goast.Name(v.ModelQualifier), v.Struct.Name)
		}
		return goast.NewIdent(v.Struct.Name)
	}
	panic("no type for QueryValue: " + v.Name)
}

func (v *QueryValue) DefineType() goast.Expr {
	t := v.Type()
	if v.IsPointer() {
		return goast.Ptr(t)
	}
	return t
}

// ReturnName is the expression that returns the scanned value.
func (v *QueryValue) ReturnName() goast.Expr {
	name := goast.NewIdent(escape(v.Name))
	if v.IsPointer() {
		return goast.Addr(name)
	}
	return name
}

func (v QueryValue) UniqueFields() []Field {
	seen := map[string]struct{}{}
	fields := make([]Field, 0, len(v.Struct.Fields))

	for _, field := range v.Struct.Fields {
		if _, found := seen[field.Name]; found {
			continue
		}
		seen[field.Name] = struct{}{}
		fields = append(fields, field)
	}

	return fields
}

// usesPqArray reports whether a value of type typ goes through pq.Array.
func (v QueryValue) usesPqArray(typ goast.Expr) bool {
	return isSlice(typ) && v.PqArrays
}

// namedArg is the argument expr passed for the parameter the query names
// name, wrapped in sql.Named when the query's placeholders are named.
func (v QueryValue) namedArg(name string, expr goast.Expr) goast.Expr {
	if !v.NamedArgs {
		return expr
	}
	return goast.Call("sql.Named", goast.Str(name), expr)
}

// Params is the list of arguments that pass the value to the query.
func (v QueryValue) Params() []goast.Expr {
	if v.isEmpty() {
		return nil
	}
	if v.Struct == nil {
		arg := goast.NewIdent(escape(v.Name))
		if !v.Column.IsSqlcSlice && v.usesPqArray(v.Typ) {
			return []goast.Expr{goast.Call("pq.Array", arg)}
		}
		return []goast.Expr{v.namedArg(v.ParamName, arg)}
	}
	var out []goast.Expr
	for _, f := range v.Struct.Fields {
		arg := v.VariableForField(f)
		if param, ok := arg.(*goast.Ident); ok {
			arg = goast.NewIdent(escape(param.Name))
		}
		if !f.HasSqlcSlice() && v.usesPqArray(f.Type) {
			out = append(out, goast.Call("pq.Array", arg))
		} else {
			out = append(out, v.namedArg(f.ParamName, arg))
		}
	}
	return out
}

func (v QueryValue) ColumnNames() []string {
	if v.Struct == nil {
		return []string{v.DBName}
	}
	names := make([]string, len(v.Struct.Fields))
	for i, f := range v.Struct.Fields {
		names[i] = f.DBName
	}
	return names
}

// ColumnNamesAsGoSlice is the []string of columns a :copyfrom query fills.
func (v QueryValue) ColumnNamesAsGoSlice() goast.Expr {
	if v.Struct == nil {
		return stringSlice(v.DBName)
	}
	names := make([]string, len(v.Struct.Fields))
	for i, f := range v.Struct.Fields {
		if f.Column != nil && f.Column.OriginalName != "" {
			names[i] = f.Column.OriginalName
		} else {
			names[i] = f.DBName
		}
	}
	return stringSlice(names...)
}

func stringSlice(values ...string) goast.Expr {
	lit := &goast.CompositeLit{Type: goast.Type("[]string")}
	for _, value := range values {
		lit.Elts = append(lit.Elts, goast.Str(value))
	}
	return lit
}

// When true, we have to build the arguments to q.db.QueryContext in addition to
// munging the SQL
func (v QueryValue) HasSqlcSlices() bool {
	if v.Struct == nil {
		return v.Column != nil && v.Column.IsSqlcSlice
	}
	for _, v := range v.Struct.Fields {
		if v.Column.IsSqlcSlice {
			return true
		}
	}
	return false
}

// Scan is the list of destinations that read a row into the value.
func (v QueryValue) Scan() []goast.Expr {
	dest := func(x, typ goast.Expr) goast.Expr {
		if v.usesPqArray(typ) {
			return goast.Call("pq.Array", goast.Addr(x))
		}
		return goast.Addr(x)
	}
	name := goast.NewIdent(v.Name)
	if v.Struct == nil {
		return []goast.Expr{dest(name, v.Typ)}
	}
	var out []goast.Expr
	for _, f := range v.Struct.Fields {
		// append any embedded fields
		if len(f.EmbedFields) > 0 {
			for _, embed := range f.EmbedFields {
				out = append(out, dest(goast.Select(name, f.Name, embed.Name), embed.Type))
			}
			continue
		}
		out = append(out, dest(goast.Select(name, f.Name), f.Type))
	}
	return out
}

// Deprecated: This method does not respect the Emit field set on the
// QueryValue. It's used for :copyfrom with go-sql-driver/mysql and should not be
// used other places.
func (v QueryValue) CopyFromMySQLFields() []Field {
	if v.Struct != nil {
		return v.Struct.Fields
	}
	return []Field{
		{
			Name:   v.Name,
			DBName: v.DBName,
			Type:   v.Typ,
		},
	}
}

// VariableForField is the expression that reads the field in a query method.
func (v QueryValue) VariableForField(f Field) goast.Expr {
	if !v.IsStruct() {
		return goast.NewIdent(v.Name)
	}
	if !v.EmitStruct() {
		return goast.NewIdent(toLowerCase(f.Name))
	}
	return goast.Select(goast.NewIdent(v.Name), f.Name)
}

// A struct used to generate methods and fields on the Queries struct
type Query struct {
	Cmd          string
	Comments     []string
	MethodName   string
	FieldName    string
	ConstantName string
	// ExecResultName is the local variable holding the sql.Result returned by
	// ExecContext for :execrows queries. It is chosen so that it does not
	// shadow a query parameter.
	ExecResultName string
	SQL            string
	SourceName     string
	Ret            QueryValue
	Arg            QueryValue
	// Used for :copyfrom
	Table *plugin.Identifier
}

func (q Query) hasRetType() bool {
	scanned := q.Cmd == metadata.CmdOne || q.Cmd == metadata.CmdMany ||
		q.Cmd == metadata.CmdBatchMany || q.Cmd == metadata.CmdBatchOne
	return scanned && !q.Ret.isEmpty()
}

// TableIdentifierAsGoSlice is the []string naming the table a :copyfrom
// query fills.
func (q Query) TableIdentifierAsGoSlice() goast.Expr {
	names := make([]string, 0, 3)
	for _, p := range []string{q.Table.Catalog, q.Table.Schema, q.Table.Name} {
		if p != "" {
			names = append(names, p)
		}
	}
	return stringSlice(names...)
}

func (q Query) TableIdentifierForMySQL() string {
	escapedNames := make([]string, 0, 3)
	for _, p := range []string{q.Table.Catalog, q.Table.Schema, q.Table.Name} {
		if p != "" {
			escapedNames = append(escapedNames, fmt.Sprintf("`%s`", p))
		}
	}
	return strings.Join(escapedNames, ".")
}

// isSlice reports whether t is a slice other than []byte, which stands for a
// single value.
func isSlice(t goast.Expr) bool {
	slice, ok := t.(*goast.ArrayType)
	if !ok || slice.Len != nil {
		return false
	}
	elem, ok := slice.Elem.(*goast.Ident)
	return !ok || elem.Name != "byte"
}
