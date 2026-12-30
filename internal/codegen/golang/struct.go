package golang

import "github.com/sqlc-dev/sqlc/internal/plugin"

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
