package sqlite

import (
	"embed"
	"sync"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/core/seed"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

// The dialect directory describes SQLite's type system, and functions.jsonl is
// its standard library. Both the analysis core and the catalog the legacy
// compiler builds read them.
//
//go:embed dialect
var dialectFS embed.FS

// Dialect returns the catalog option that seeds SQLite's type system.
func Dialect() core.Option {
	return seed.Dialect(dialectFS, "dialect")
}

// nullWithArgument are the functions whose result is NULL when an argument
// is. The analysis core works that out for each call from the dialect's
// propagate_nullable, but the compiler only has one answer per function, so
// the ones it has always called nullable are marked here.
var nullWithArgument = map[string]bool{
	"format": true,
	"instr":  true,
	"length": true,
	"printf": true,
}

// stdlib is SQLite's functions in the form the catalog uses. They are embedded
// in the binary and never change within a run, so they are read once.
var stdlib = sync.OnceValue(func() []*catalog.Function {
	funcs, err := seed.Functions(dialectFS, "dialect")
	if err != nil {
		// A failure here means sqlc was built from a broken tree, which no
		// caller can do anything about.
		panic(err)
	}
	for _, fn := range funcs {
		if nullWithArgument[fn.Name] {
			fn.ReturnTypeNullable = true
		}
	}
	return funcs
})
