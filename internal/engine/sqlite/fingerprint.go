package sqlite

import (
	"fmt"
	"reflect"
	"strings"

	meyer "github.com/sqlc-dev/meyer/ast"
)

// Fingerprint reduces a query to its whole syntax tree, written out without
// positions. Two queries only share one if meyer parses them the same way,
// apart from differences in spelling that can't change what a query does:
// case, whitespace, comments, redundant parentheses and optional keywords.
//
// sqlc fmt uses it to prove that a formatted statement is still the query the
// author wrote. It reads the tree by reflection so that syntax the converter
// doesn't know about, or a field that a new version of meyer adds, counts as
// a difference instead of being lost.
func (p *Parser) Fingerprint(sql string) (string, error) {
	file, err := parseOptions.ParseFile(sql)
	if err != nil {
		return "", normalizeErr(err)
	}
	var b strings.Builder
	for _, stmt := range file.Stmts {
		writeTree(&b, reflect.ValueOf(stmt))
		b.WriteString(";")
	}
	return b.String(), nil
}

// ignoredFields are the fields that record how something was spelled.
var ignoredFields = map[reflect.Type]map[string]bool{
	reflect.TypeFor[meyer.AlterTableStmt](): {"ColumnKeyword": true},
	reflect.TypeFor[meyer.BindParam]():      {"Raw": true},
	reflect.TypeFor[meyer.Limit]():          {"Comma": true},
	reflect.TypeFor[meyer.JoinOperator]():   {"Words": true},
	reflect.TypeFor[meyer.ResultColumn]():   {"HasAs": true},
	reflect.TypeFor[meyer.TableRef]():       {"HasAs": true},
	reflect.TypeFor[meyer.TypeName]():       {"Raw": true},
}

var spanType = reflect.TypeFor[meyer.Span]()

func writeTree(b *strings.Builder, v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		// SQLite reads a double-quoted name in an expression as a string
		// when no column has that name, so the quotes have to stay.
		if id, ok := v.Interface().(*meyer.Ident); ok && id != nil && id.Quote == meyer.QuoteDouble {
			b.WriteString("quoted ")
		}
		writeTree(b, v.Elem())

	case reflect.Pointer:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		switch n := v.Interface().(type) {
		case *meyer.ParenExpr:
			writeTree(b, reflect.ValueOf(n.X))
			return
		case *meyer.Ident:
			// Names are case-insensitive.
			fmt.Fprintf(b, "%q", strings.ToLower(n.Name))
			return
		case *meyer.Literal:
			value := n.Value
			if n.Kind != meyer.LitString {
				value = strings.ToLower(value)
			}
			fmt.Fprintf(b, "literal(%d %q)", n.Kind, value)
			return
		}
		writeTree(b, v.Elem())

	case reflect.Struct:
		t := v.Type()
		b.WriteString(t.Name())
		b.WriteString("{")
		for i := range t.NumField() {
			f := t.Field(i)
			if f.Type == spanType || ignoredFields[t][f.Name] {
				continue
			}
			b.WriteString(f.Name)
			b.WriteString(":")
			if t == reflect.TypeFor[meyer.JoinOperator]() && f.Name == "Type" {
				// JOIN and INNER JOIN are the same join.
				fmt.Fprint(b, meyer.JoinType(v.Field(i).Int())&^meyer.JoinInner)
			} else {
				writeTree(b, v.Field(i))
			}
			b.WriteString(" ")
		}
		b.WriteString("}")

	case reflect.Slice:
		b.WriteString("[")
		for i := range v.Len() {
			writeTree(b, v.Index(i))
			b.WriteString(" ")
		}
		b.WriteString("]")

	case reflect.String:
		fmt.Fprintf(b, "%q", v.String())

	default:
		fmt.Fprint(b, v.Interface())
	}
}
