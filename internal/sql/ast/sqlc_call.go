package ast

import "github.com/sqlc-dev/sqlc/internal/sql/format"

// SqlcCall is a call to one of sqlc's own functions, such as
// sqlc.narg('name'), kept as the author wrote it. Only sqlc fmt creates one:
// the compiler replaces these calls before it parses a query.
type SqlcCall struct {
	Text     string
	Location int
}

func (n *SqlcCall) Pos() int {
	return n.Location
}

func (n *SqlcCall) Format(buf *TrackedBuffer, d format.Dialect) {
	if n == nil {
		return
	}
	buf.WriteString(n.Text)
}
