package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// Constant is one value of an enum.
type Constant struct {
	Name  string
	Type  string
	Value string
}

// Enum is an enum of the schema.
type Enum struct {
	Name      string
	Comment   string
	Constants []Constant
	NameTags  map[string]string
	ValidTags map[string]string
}

func (e Enum) NameTag() string {
	return TagsToString(e.NameTags)
}

func (e Enum) ValidTag() string {
	return TagsToString(e.ValidTags)
}

// Struct is a struct to declare: a table of the schema, or the parameters or
// the row of a query.
type Struct struct {
	Table   *plugin.Identifier
	Name    string
	Fields  []Field
	Comment string
	// IsModel is true for table structs that live in the models file. When
	// the models file is generated into a different Go package, references
	// to these types from query files must be qualified.
	IsModel bool
}

// Field is a field of a struct.
type Field struct {
	Name   string // CamelCased name for Go
	DBName string // Name as used in the DB
	// ParamName is the name of the placeholder a parameter is bound by,
	// when the query names it; empty otherwise and for row fields.
	ParamName string
	Type      goast.Expr
	Tags      map[string]string
	Comment   string
	Column    *plugin.Column
	// EmbedFields contains the embedded fields that require scanning.
	EmbedFields []Field
}

func (gf Field) Tag() string {
	return TagsToString(gf.Tags)
}

func (gf Field) HasSqlcSlice() bool {
	return gf.Column.IsSqlcSlice
}

func TagsToString(tags map[string]string) string {
	if len(tags) == 0 {
		return ""
	}
	tagParts := make([]string, 0, len(tags))
	for key, val := range tags {
		tagParts = append(tagParts, fmt.Sprintf("%s:%q", key, val))
	}
	sort.Strings(tagParts)
	return strings.Join(tagParts, " ")
}

// IsSlice reports whether t is a slice other than []byte, which stands for a
// single value.
func IsSlice(t goast.Expr) bool {
	slice, ok := t.(*goast.ArrayType)
	if !ok || slice.Len != nil {
		return false
	}
	elem, ok := slice.Elem.(*goast.Ident)
	return !ok || elem.Name != "byte"
}
