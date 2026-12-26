package preprocess

import (
	"github.com/sqlc-dev/sqlc/internal/config"
)

// Style is the native placeholder syntax a dialect uses for bind parameters.
type Style int

const (
	// StyleDollar numbers parameters as $1, $2, ... (PostgreSQL)
	StyleDollar Style = iota
	// StyleQuestion uses an unnumbered ? for every parameter (MySQL)
	StyleQuestion
	// StyleOrdinal numbers parameters as ?1, ?2, ... (SQLite)
	StyleOrdinal
)

// Dialect describes the lexical rules the preprocessor needs to walk a query
// without parsing it: how the dialect quotes strings and identifiers, how it
// writes comments and which placeholder syntax it accepts.
//
// The preprocessor never interprets SQL. It only needs to know enough to skip
// the regions of a query where sqlc syntax must not be rewritten.
type Dialect struct {
	// Style is the native placeholder syntax used for rewritten parameters.
	Style Style

	// AtSign reports whether a bare "@name" is sqlc named-parameter syntax.
	// It is false for MySQL, where "@name" is a user variable.
	AtSign bool

	// ColonDollar reports whether ":name" and "$name" are bind parameters. They
	// are SQLite's own syntax, and name a parameter the way "@name" does.
	ColonDollar bool

	// DollarQuote reports whether $tag$ ... $tag$ string literals are valid.
	DollarQuote bool

	// DollarNumber reports whether $1 is a bind parameter.
	DollarNumber bool

	// Question reports whether ? is a bind parameter.
	Question bool

	// Backtick reports whether `ident` is a quoted identifier.
	Backtick bool

	// HashComment reports whether # starts a line comment.
	HashComment bool

	// DoubleQuoteString reports whether "..." is a string literal rather than
	// a quoted identifier. MySQL treats it as a string unless ANSI_QUOTES is
	// enabled.
	DoubleQuoteString bool

	// NestedBlockComment reports whether /* ... /* ... */ ... */ nests.
	NestedBlockComment bool

	// Backslash reports whether a backslash escapes the next character inside
	// a string literal.
	Backslash bool

	// FoldIdentifier reports whether the dialect lowercases unquoted
	// identifiers. It decides the case of a parameter named by a bare
	// reference, e.g. sqlc.arg(FooBar).
	FoldIdentifier bool

	// NoSlice reports whether sqlc.slice is rejected. A dialect that numbers
	// its parameters ($1) binds a list as one value, and the Go code that
	// sqlc.slice generates only expands "?" placeholders, so it would bind
	// the first element and return wrong rows without an error.
	NoSlice bool
}

var dialects = map[config.Engine]Dialect{
	config.EnginePostgreSQL: {
		Style:              StyleDollar,
		AtSign:             true,
		DollarQuote:        true,
		DollarNumber:       true,
		NestedBlockComment: true,
		FoldIdentifier:     true,
	},
	config.EngineMySQL: {
		Style:             StyleQuestion,
		Question:          true,
		Backtick:          true,
		HashComment:       true,
		DoubleQuoteString: true,
		Backslash:         true,
		FoldIdentifier:    true,
	},
	config.EngineSQLite: {
		Style:       StyleOrdinal,
		AtSign:      true,
		ColonDollar: true,
		Question:    true,
		Backtick:    true,
		Backslash:   true,
	},
	// DuckDB binds with $1 like PostgreSQL and accepts $$ ... $$ strings. A
	// bare ? is left to the engine, as it was before DuckDB had an entry.
	config.EngineDuckDB: {
		Style:        StyleDollar,
		AtSign:       true,
		DollarQuote:  true,
		DollarNumber: true,
		NoSlice:      true,
	},
	// ClickHouse binds with an unnumbered ?, like MySQL, and its identifiers
	// keep their case.
	config.EngineClickHouse: {
		Style:     StyleQuestion,
		Question:  true,
		Backtick:  true,
		Backslash: true,
	},
}

// DialectFor returns the lexical rules for an engine, and whether the engine is
// preprocessed at all. GoogleSQL is not: it handles its own parameter syntax,
// so its queries reach the parser unchanged.
func DialectFor(engine config.Engine) (Dialect, bool) {
	d, ok := dialects[engine]
	return d, ok
}

// hasNamedSupport reports whether repeated uses of the same parameter name can
// share a single placeholder. MySQL sends an argument per "?", so every
// occurrence needs its own number.
func (d Dialect) hasNamedSupport() bool {
	return d.Style != StyleQuestion
}
