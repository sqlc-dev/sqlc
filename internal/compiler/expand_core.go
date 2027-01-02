package compiler

import (
	"regexp"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/source"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// expandCore rewrites the stars in a query's text with the columns the core
// analyzer resolved them to. The analyzer has already walked the statement and
// its subqueries, so there is nothing left to look up here: what remains is
// deciding how each name is written, which the dialect says.
func (c *Compiler) expandCore(raw *ast.RawStmt, stars []core.StarExpansion) ([]source.Edit, error) {
	if len(stars) == 0 {
		return nil, nil
	}
	outputFunctions, err := c.coreCatalog.OutputFunctions()
	if err != nil {
		return nil, err
	}
	idents := identWriter{
		quoteChar:    c.coreCatalog.IdentifierQuote(),
		unquotedCase: c.coreCatalog.UnquotedIdentifierCase(),
		isReserved:   c.parser.IsReservedKeyword,
	}
	edits := make([]source.Edit, 0, len(stars))
	seen := make(map[int]bool, len(stars))
	for _, star := range stars {
		// The analyzer types an expression again when a later clause refers to
		// the output name it was given, so "SELECT (SELECT * FROM t) AS x ...
		// GROUP BY x" reports the star in the subquery once per pass. The
		// passes agree on what the star covers, and editing the same reference
		// twice would overlap, so only the first is kept.
		if seen[star.Location] {
			continue
		}
		seen[star.Location] = true

		// Everything before the star qualifies it: "foo.*" is scoped to foo,
		// while a bare "*" covers every relation in the FROM clause.
		// The qualifier may have a schema of its own, and each part is written
		// as a separate identifier.
		qualifier := star.Fields[:len(star.Fields)-1]
		parts := make([]string, 0, len(qualifier))
		for _, part := range qualifier {
			parts = append(parts, idents.write(part))
		}
		scope := strings.Join(parts, ".")

		// An unqualified star that covers more than one relation may name the
		// same column twice, so those are written with their relation.
		counts := map[string]int{}
		if scope == "" {
			for _, col := range star.Columns {
				counts[col.Name]++
			}
		}

		cols := make([]string, 0, len(star.Columns))
		for _, col := range star.Columns {
			cname := col.Name
			if star.Alias != "" {
				cname = star.Alias
			}
			cname = idents.write(cname)
			if scope != "" {
				cname = scope + "." + cname
			}
			if counts[cname] > 1 {
				cname = idents.write(col.Relation) + "." + cname
			}

			// A dialect can store a type in a form clients can't read, as
			// SQLite does jsonb, and names the function that converts it.
			if fn, ok := outputFunctions[strings.ToLower(col.DataType)]; ok {
				cname = fn + "(" + cname + ")"
			}
			cols = append(cols, cname)
		}

		edits = append(edits, source.Edit{
			Location: star.Location - raw.StmtLocation,
			OldFunc:  idents.measure(star.Fields),
			New:      strings.Join(cols, ", "),
		})
	}
	return edits, nil
}

var lowerCaseIdent = regexp.MustCompile(`^[a-z_][a-z0-9_$]*$`)

// identWriter writes identifiers the way the dialect does.
type identWriter struct {
	quoteChar string
	// unquotedCase is the case an unquoted identifier is folded to, if any.
	unquotedCase string
	isReserved   func(string) bool
}

func (w identWriter) quote(ident string) string {
	return w.quoteChar + ident + w.quoteChar
}

// write quotes an identifier that would not be read back as itself bare: a
// reserved word, or a name that isn't in the case the dialect folds to.
func (w identWriter) write(ident string) string {
	if w.isReserved(ident) || (w.unquotedCase == "lower" && !lowerCaseIdent.MatchString(ident)) {
		return w.quote(ident)
	}
	return ident
}

// measure returns a function that says how much of the query text a star
// reference occupies, whether or not each of its parts was written quoted, so
// that an edit replaces the reference and nothing else.
func (w identWriter) measure(parts []string) func(string) int {
	return func(s string) int {
		length := 0
		for i, part := range parts {
			if i > 0 {
				length++
			}
			if quoted := w.quote(part); part != "*" && strings.HasPrefix(s[length:], quoted) {
				length += len(quoted)
			} else {
				length += len(part)
			}
		}
		return length
	}
}
