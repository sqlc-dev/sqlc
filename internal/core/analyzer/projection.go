package analyzer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (a *analyzer) projectTarget(rt *ast.ResTarget) error {
	// A column reference's field list is flattened once here and threaded
	// through the star check, the star expansion and the output name.
	var fields []string
	if cr, ok := rt.Val.(*ast.ColumnRef); ok {
		fields = flattenFields(cr.Fields)
		if isStar(fields) {
			return a.emitStar(rt, fields)
		}
	}

	var t exprType
	var err error
	typed := false
	if a.cat.ExpandsUnnest() {
		if fc, ok := rt.Val.(*ast.FuncCall); ok {
			expanded, ut, uerr := a.projectUnnest(fc)
			if uerr != nil {
				return uerr
			}
			if expanded {
				return nil
			}
			if ut != nil {
				t = *ut
				typed = true
			}
		}
	}
	if !typed {
		t, err = a.typeExpr(rt.Val)
		if err != nil {
			return err
		}
	}
	// A placeholder selected directly is named by its alias and, when nothing
	// constrains it, typed as the dialect types such a placeholder.
	if pr, ok := rt.Val.(*ast.ParamRef); ok {
		if rt.Name != nil && *rt.Name != "" {
			if p := a.params[pr.Number]; p.Name == "" && len(a.columns) >= len(a.into) {
				p.Name = *rt.Name
				a.params[pr.Number] = p
			}
		}
		if t.typeOID == 0 && t.expr == nil {
			if oid, ok := a.cat.UntypedTypeOID(); ok {
				t = exprType{typeOID: oid, nullable: true}
			}
		}
	}
	col := core.Column{
		Name:               targetName(rt, fields),
		TypeOID:            t.typeOID,
		NotNull:            !t.nullable,
		SourceClassOID:     t.sourceClassOID,
		SourceAttributeOID: t.sourceAttributeOID,
	}
	col.DataType, col.IsArray = a.typeNameOf(t)
	col.Type = a.typeExprOf(t)
	a.decorateSource(&col, t.sourceAttributeOID, t.sourceTableAlias)
	if rt.Name == nil || *rt.Name == "" {
		// A column whose own name is dotted, as ClickHouse's n.a is, is
		// reported under that name rather than its last part.
		if col.Source != nil && strings.Contains(col.Source.Column, ".") {
			col.Name = col.Source.Column
		}
		a.qualifyDuplicate(&col, t.sourceTableAlias)
	}
	a.columns = append(a.columns, col)
	return nil
}

// qualifyDuplicate names a column after its relation when an earlier result
// column from another relation already has its name, in a dialect that
// does so.
func (a *analyzer) qualifyDuplicate(col *core.Column, alias string) {
	if alias == "" || !a.cat.QualifiesDuplicateColumns() {
		return
	}
	for _, prev := range a.columns {
		if prev.Name != col.Name {
			continue
		}
		prevAlias := ""
		if prev.Source != nil {
			prevAlias = prev.Source.TableAlias
		}
		if prevAlias != alias {
			col.Name = alias + "." + col.Name
			return
		}
	}
}

func (a *analyzer) decorateSource(col *core.Column, attOID int64, tableAlias string) {
	if attOID == 0 {
		return
	}
	ad, err := a.cat.LookupAttribute(attOID)
	if err != nil {
		return
	}
	col.Source = &core.ColumnSource{
		Schema:     ad.Schema,
		Table:      ad.Table,
		TableAlias: tableAlias,
		Column:     ad.Column,
	}
	col.DeclType = ad.DeclType
	col.IsPrimaryKey = ad.IsPrimaryKey
	col.IsUnique = ad.IsUnique
	col.IsAutoIncrement = ad.AutoIncrement
}

// targetName picks the output name for a target. fields is the already
// flattened field list when rt.Val is a column reference, and nil otherwise.
func targetName(rt *ast.ResTarget, fields []string) string {
	if rt.Name != nil && *rt.Name != "" {
		return *rt.Name
	}
	if len(fields) > 0 {
		return fields[len(fields)-1]
	}
	if fc, ok := rt.Val.(*ast.FuncCall); ok {
		if name := funcCallName(fc); name != "" {
			return name
		}
	}
	// A composite value's field names the column it is selected as.
	if ind, ok := rt.Val.(*ast.A_Indirection); ok {
		if items := listItems(ind.Indirection); len(items) > 0 {
			if field, ok := items[len(items)-1].(*ast.String); ok {
				return field.Str
			}
		}
	}
	return "?column?"
}

func isStar(fields []string) bool {
	return len(fields) > 0 && fields[len(fields)-1] == "*"
}

func (a *analyzer) emitStar(rt *ast.ResTarget, fields []string) error {
	relName := ""
	rels := a.scope.rels
	if len(fields) > 1 {
		relName = fields[0]
		rels = a.relationsNamed(relName)
		// The star of a column expands a composite value rather than a
		// relation, as DuckDB's struct_column.* does.
		if len(rels) == 0 {
			_, _, ok, err := a.resolveColumn("", relName)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("unknown relation %q", relName)
			}
		}
	}
	// The star is reported along with the columns it covers, so the query text
	// can be rewritten to name them.
	star := core.StarExpansion{Location: rt.Location, Fields: fields}
	if rt.Name != nil {
		star.Alias = *rt.Name
	}
	writable := true
	for _, rel := range rels {
		a.columns = slices.Grow(a.columns, len(rel.cols))
		star.Columns = slices.Grow(star.Columns, len(rel.cols))
		writable = writable && !repeatsColumn(rel)
		for _, c := range rel.cols {
			if c.Hidden {
				continue
			}
			col := core.Column{
				Name:               c.Name,
				TypeOID:            c.TypeOID,
				NotNull:            c.NotNull,
				SourceClassOID:     rel.classOID,
				SourceAttributeOID: c.AttOID,
			}
			t := exprType{typeOID: c.TypeOID, expr: c.Type, nullable: !c.NotNull}
			col.DataType, col.IsArray = a.typeNameOf(t)
			col.Type = a.typeExprOf(t)
			a.decorateSource(&col, c.AttOID, rel.alias)
			a.qualifyDuplicate(&col, rel.alias)
			a.columns = append(a.columns, col)
			star.Columns = append(star.Columns, core.StarColumn{
				Relation: rel.alias,
				Name:     c.Name,
				DataType: col.DataType,
			})
		}
	}
	// A relation that names two columns alike, as unnest(a, b) does, has no way
	// to refer to either, so the query keeps its star.
	if writable {
		a.recordStar(star)
	}
	return nil
}

// repeatsColumn reports whether two of a relation's columns share a name.
func repeatsColumn(rel scopeRel) bool {
	seen := make(map[string]bool, len(rel.cols))
	for _, c := range rel.cols {
		if c.Hidden {
			continue
		}
		if seen[c.Name] {
			return true
		}
		seen[c.Name] = true
	}
	return false
}

func (a *analyzer) projectUnnest(fc *ast.FuncCall) (bool, *exprType, error) {
	input, depth, ok := parseUnnestArgs(fc)
	if !ok {
		return false, nil, nil
	}
	t, err := a.typeExpr(input)
	if err != nil {
		return false, nil, err
	}
	elem, rem, peeled := unnestPeelArrays(a.exprOf(t), depth)
	if rem != 0 && isNamedStruct(elem) {
		a.emitStructFields(elem, rem)
		return true, nil, nil
	}
	if peeled > 0 {
		res := a.lookupType(elem)
		res.nullable = true
		return false, &res, nil
	}
	return false, &exprType{nullable: true}, nil
}

func (a *analyzer) emitStructFields(s *core.TypeExpr, depth int64) {
	nextDepth := depth
	if nextDepth > 0 {
		nextDepth--
	}
	for _, arg := range s.Args {
		if nextDepth != 0 && isNamedStruct(arg.Type) {
			a.emitStructFields(arg.Type, nextDepth)
			continue
		}
		ft := a.lookupType(arg.Type)
		ft.nullable = true
		col := core.Column{
			Name:    arg.Label,
			TypeOID: ft.typeOID,
			NotNull: !ft.nullable,
		}
		col.DataType, col.IsArray = a.typeNameOf(ft)
		col.Type = a.typeExprOf(ft)
		a.columns = append(a.columns, col)
	}
}
