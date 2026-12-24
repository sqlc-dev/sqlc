package ast

import "github.com/sqlc-dev/sqlc/internal/sql/format"

// A_Indirection takes something out of a value: an array's element or slice,
// or a composite value's field.
type A_Indirection struct {
	Tag NodeTag[A_Indirection] `json:"tag"`

	Arg         Node  `json:"arg,omitempty"`
	Indirection *List `json:"indirection,omitempty"`
}

func (n *A_Indirection) Pos() int {
	return 0
}

func (n *A_Indirection) Format(buf *TrackedBuffer, d format.Dialect) {
	if n == nil || n.Indirection == nil {
		return
	}
	// A column can be subscripted as it is, but its name would run into a
	// field's, and any other expression has to be parenthesized for either.
	parens := true
	switch n.Arg.(type) {
	case *ParamRef:
		parens = false
	case *ColumnRef:
		if len(n.Indirection.Items) > 0 {
			_, subscript := n.Indirection.Items[0].(*A_Indices)
			parens = !subscript
		}
	}
	if parens {
		buf.WriteString("(")
	}
	buf.astFormat(n.Arg, d)
	if parens {
		buf.WriteString(")")
	}
	for _, item := range n.Indirection.Items {
		switch v := item.(type) {
		case *String:
			buf.WriteString(".")
			buf.WriteString(d.QuoteIdent(v.Str))
		case *A_Star:
			buf.WriteString(".*")
		default:
			buf.astFormat(item, d)
		}
	}
}
