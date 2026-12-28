package preprocess

import (
	"strings"

	"github.com/sqlc-dev/sqlc/internal/config"
)

// Mask replaces every sqlc.* call in src with a native placeholder of the same
// length, and returns the calls keyed by their offset.
//
// File rewrites a query for the database, which loses what the author wrote.
// Mask is for tools that print the query back, such as sqlc fmt: an engine
// that has no schema-qualified functions can parse the result, every offset
// in it is also an offset in src, and the placeholder found at a call's offset
// stands for that call. @name and native placeholders are left alone.
//
// A call that is invalid, or that has a comment inside it, is not masked.
func Mask(engine config.Engine, src string) (string, map[int]string) {
	d, ok := DialectFor(engine)
	if !ok {
		return src, nil
	}
	l := &lexer{d: d, src: src}
	calls := map[int]string{}
	masked := []byte(src)
	for _, span := range l.statements() {
		for _, occ := range l.scan(span[0], span[1]) {
			if occ.err != nil || occ.call == "" {
				continue
			}
			calls[occ.start] = occ.call
			copy(masked[occ.start:occ.end], d.mask(occ.end-occ.start, isIdentPart(l.at(occ.end))))
		}
	}
	return string(masked), calls
}

// mask returns a placeholder that is n bytes long. Numbered placeholders are
// padded with leading zeros, so that a statement still ends where it did; the
// last byte is a space when the text after it would join the number.
func (d Dialect) mask(n int, joined bool) string {
	end := ""
	if joined {
		end = " "
	}
	switch d.Style {
	case StyleDollar:
		return "$" + strings.Repeat("0", n-2-len(end)) + "1" + end
	case StyleOrdinal:
		return "?" + strings.Repeat("0", n-2-len(end)) + "1" + end
	default:
		return "?" + strings.Repeat(" ", n-1)
	}
}
