package gotype

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// StructName is the exported Go name for a name in the database.
func StructName(name string, options *opts.Options) string {
	if rename := options.Rename[name]; rename != "" {
		return rename
	}
	var out strings.Builder
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		if unicode.IsDigit(r) {
			return r
		}
		return rune('_')
	}, name)

	for p := range strings.SplitSeq(name, "_") {
		if _, found := options.InitialismsMap[p]; found {
			out.WriteString(strings.ToUpper(p))
		} else {
			out.WriteString(strings.Title(p))
		}
	}

	// If a name has a digit as its first char, prepand an underscore to make it a valid Go name.
	r, _ := utf8.DecodeRuneInString(out.String())
	if unicode.IsDigit(r) {
		return "_" + out.String()
	} else {
		return out.String()
	}
}

// enumStructName is the Go type generated for the schema's enum of the given
// name, which carries its schema unless that is the default one. It is empty
// when there is no such enum.
func enumStructName(req *plugin.GenerateRequest, options *opts.Options, name string) string {
	schemaName, bare, ok := strings.Cut(name, ".")
	if !ok {
		schemaName, bare = req.Catalog.DefaultSchema, name
	}
	for _, schema := range req.Catalog.Schemas {
		if schema.Name != schemaName {
			continue
		}
		for _, enum := range schema.Enums {
			if enum.Name != bare {
				continue
			}
			if schema.Name != req.Catalog.DefaultSchema {
				bare = schema.Name + "_" + bare
			}
			return StructName(bare, options)
		}
	}
	return ""
}
