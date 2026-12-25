package golang

import (
	"go/token"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
)

// modelsFile builds the file with the schema's enums and tables.
func (g *generator) modelsFile(string) *goast.File {
	f := g.file(g.Options.ModelsPackage(), "")
	for _, e := range g.Enums {
		f.Decls = append(f.Decls, g.enumDecls(e)...)
	}
	for _, s := range g.Structs {
		f.Decls = append(f.Decls, modelStruct(s))
	}
	return f
}

func modelStruct(s Struct) goast.Decl {
	typ := &goast.StructType{}
	for _, f := range s.Fields {
		typ.Fields = append(typ.Fields, &goast.Field{
			Doc:  schemaComment(f.Comment),
			Name: f.Name,
			Type: f.Type,
			Tag:  f.Tag(),
		})
	}
	return &goast.TypeDecl{Doc: schemaComment(s.Comment), Name: s.Name, Type: typ}
}

// schemaComment is a comment from the schema, if there is one.
func schemaComment(text string) goast.Doc {
	if text == "" {
		return nil
	}
	return goast.Comment(text)
}

func (g *generator) enumDecls(e Enum) []goast.Decl {
	constants := &goast.ValueDecl{Tok: token.CONST, Grouped: true}
	for _, c := range e.Constants {
		constants.Specs = append(constants.Specs, &goast.ValueSpec{
			Name:  c.Name,
			Type:  goast.NewIdent(c.Type),
			Value: verbatim(c.Value),
		})
	}
	decls := []goast.Decl{
		&goast.TypeDecl{Doc: schemaComment(e.Comment), Name: e.Name, Type: goast.Name("string")},
		constants,
		enumScan(e),
		nullEnumStruct(e),
		nullEnumScan(e),
		nullEnumValue(e),
	}
	if g.Options.EmitEnumValidMethod {
		decls = append(decls, enumValid(e))
	}
	if g.Options.EmitAllEnumValues {
		decls = append(decls, allEnumValues(e))
	}
	return decls
}

// enumConstants lists the names of the enum's constants.
func enumConstants(e Enum) []goast.Expr {
	names := make([]goast.Expr, len(e.Constants))
	for i, c := range e.Constants {
		names[i] = goast.NewIdent(c.Name)
	}
	return names
}

func enumScan(e Enum) goast.Decl {
	convert := func(typ string) *goast.CaseClause {
		return &goast.CaseClause{
			List: []goast.Expr{goast.Type(typ)},
			Body: []goast.Stmt{&goast.AssignStmt{
				Lhs: []goast.Expr{&goast.StarExpr{X: goast.Name("e")}},
				Tok: token.ASSIGN,
				Rhs: []goast.Expr{&goast.CallExpr{
					Fun:  goast.NewIdent(e.Name),
					Args: goast.Names("s"),
				}},
			}},
		}
	}
	return &goast.FuncDecl{
		Recv: goast.NewParam("e", goast.Ptr(goast.NewIdent(e.Name))),
		Name: "Scan",
		Type: goast.Signature(goast.Params("src", "any"), "error"),
		Body: []goast.Stmt{
			&goast.TypeSwitchStmt{
				Bind: "s",
				X:    goast.Name("src"),
				Cases: []*goast.CaseClause{
					convert("[]byte"),
					convert("string"),
					{
						Default: true,
						Body: []goast.Stmt{
							goast.Return(errorf("unsupported scan type for "+e.Name+": %T", "src")),
						},
					},
				},
			},
			goast.Return(goast.Name("nil")),
		},
	}
}

func nullEnumStruct(e Enum) goast.Decl {
	return &goast.TypeDecl{Name: "Null" + e.Name, Type: &goast.StructType{Fields: []*goast.Field{
		{Name: e.Name, Type: goast.NewIdent(e.Name), Tag: e.NameTag()},
		{
			Name:    "Valid",
			Type:    goast.Name("bool"),
			Tag:     e.ValidTag(),
			Comment: "Valid is true if " + e.Name + " is not NULL",
		},
	}}}
}

func nullEnumScan(e Enum) goast.Decl {
	return &goast.FuncDecl{
		Doc:  goast.Comment("Scan implements the Scanner interface."),
		Recv: goast.NewParam("ns", goast.Ptr(goast.NewIdent("Null"+e.Name))),
		Name: "Scan",
		Type: goast.Signature(goast.Params("value", "any"), "error"),
		Body: []goast.Stmt{
			goast.If(goast.Binary(goast.Name("value"), token.EQL, goast.Name("nil")),
				&goast.AssignStmt{
					Lhs: []goast.Expr{goast.Select(goast.Name("ns"), e.Name), goast.Name("ns.Valid")},
					Tok: token.ASSIGN,
					Rhs: []goast.Expr{goast.Str(""), goast.Name("false")},
				},
				goast.Return(goast.Name("nil")),
			),
			goast.Assign("ns.Valid", goast.Name("true")),
			goast.Return(goast.CallMethod(goast.Select(goast.Name("ns"), e.Name), "Scan", goast.Name("value"))),
		},
	}
}

func nullEnumValue(e Enum) goast.Decl {
	return &goast.FuncDecl{
		Doc:  goast.Comment("Value implements the driver Valuer interface."),
		Recv: goast.NewParam("ns", goast.NewIdent("Null"+e.Name)),
		Name: "Value",
		Type: goast.Signature(nil, "driver.Value", "error"),
		Body: []goast.Stmt{
			goast.If(goast.Not(goast.Name("ns.Valid")),
				goast.Return(goast.Names("nil", "nil")...),
			),
			goast.Return(goast.Call("string", goast.Select(goast.Name("ns"), e.Name)), goast.Name("nil")),
		},
	}
}

func enumValid(e Enum) goast.Decl {
	return &goast.FuncDecl{
		Recv: goast.NewParam("e", goast.NewIdent(e.Name)),
		Name: "Valid",
		Type: goast.Signature(nil, "bool"),
		Body: []goast.Stmt{
			&goast.SwitchStmt{
				Tag: goast.Name("e"),
				Cases: []*goast.CaseClause{{
					List:      enumConstants(e),
					Multiline: true,
					Body:      []goast.Stmt{goast.Return(goast.Name("true"))},
				}},
			},
			goast.Return(goast.Name("false")),
		},
	}
}

func allEnumValues(e Enum) goast.Decl {
	values := goast.SliceOf(goast.NewIdent(e.Name))
	return &goast.FuncDecl{
		Name: "All" + e.Name + "Values",
		Type: &goast.FuncType{Results: []goast.Expr{values}},
		Body: []goast.Stmt{goast.Return(&goast.CompositeLit{
			Type:      values,
			Elts:      enumConstants(e),
			Multiline: true,
		})},
	}
}
