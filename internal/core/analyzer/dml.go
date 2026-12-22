package analyzer

import (
	"fmt"
	"slices"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

func (a *analyzer) analyzeInsert(s *ast.InsertStmt) error {
	if s.Relation == nil {
		return fmt.Errorf("insert: missing relation")
	}
	if err := a.bindCTEs(s.WithClause); err != nil {
		return err
	}
	rel, err := a.bindRangeVar(s.Relation)
	if err != nil {
		return err
	}
	a.scope = &scope{rels: []scopeRel{rel}}

	targets, err := insertTargets(rel, s.Cols)
	if err != nil {
		return err
	}
	source, err := a.bindInsertValues(s.SelectStmt, rel, targets)
	if err != nil {
		return err
	}
	if err := a.typeOnConflict(s.OnConflictClause, rel); err != nil {
		return fmt.Errorf("on conflict: %w", err)
	}
	if err := a.typeOnDuplicateKey(s.OnDuplicateKeyUpdate, rel, targets, source); err != nil {
		return fmt.Errorf("on duplicate key: %w", err)
	}
	return a.projectReturning(s.ReturningList)
}

// typeOnConflict types the DO UPDATE of an upsert, which sees the row in the
// table and, as excluded, the one that was to be inserted.
func (a *analyzer) typeOnConflict(c *ast.OnConflictClause, rel scopeRel) error {
	if c == nil {
		return nil
	}
	if c.Infer != nil {
		if _, err := a.typeExpr(c.Infer.WhereClause); err != nil {
			return fmt.Errorf("where: %w", err)
		}
	}
	excluded := scopeRel{alias: "excluded", classOID: rel.classOID, qualified: true, cols: rel.cols}
	defer a.binding(&scope{rels: []scopeRel{rel, excluded}})()
	if err := a.bindAssignments(rel, c.TargetList); err != nil {
		return err
	}
	if _, err := a.typeExpr(c.WhereClause); err != nil {
		return fmt.Errorf("where: %w", err)
	}
	return nil
}

// typeOnDuplicateKey types the assignments of ON DUPLICATE KEY UPDATE, which
// see the row in the table, the one that was to be inserted when the statement
// names it, and the relations an INSERT ... SELECT reads from.
func (a *analyzer) typeOnDuplicateKey(d *ast.OnDuplicateKeyUpdate, rel scopeRel, targets []core.ClassColumn, source *scope) error {
	if d == nil {
		return nil
	}
	sc := &scope{rels: []scopeRel{rel}}
	if d.RowAlias != nil && d.RowAlias.Aliasname != nil {
		row := scopeRel{alias: *d.RowAlias.Aliasname, classOID: rel.classOID, qualified: true, cols: rel.cols}
		// Column aliases name the inserted columns, and need no qualifier.
		if len(listItems(d.RowAlias.Colnames)) > 0 {
			row.cols = slices.Clone(targets)
			row.qualified = false
			renameColumns(&row, d.RowAlias.Colnames)
		}
		sc.rels = append(sc.rels, row)
	}
	defer a.binding(sc)()
	outer := a.outer
	a.outer = source
	defer func() { a.outer = outer }()
	return a.bindAssignments(rel, d.TargetList)
}

// bindAssignments types the values a SET list assigns to columns of rel.
func (a *analyzer) bindAssignments(rel scopeRel, l *ast.List) error {
	for _, item := range listItems(l) {
		rt, ok := item.(*ast.ResTarget)
		if !ok || rt.Name == nil {
			continue
		}
		col, ok := findColumn(rel, *rt.Name)
		if !ok {
			return fmt.Errorf("unknown column %q", *rt.Name)
		}
		val := rt.Val
		// "(a, b) = (x, y)" reports the whole row with every column. A
		// subquery there is typed once, with the first.
		if ref, ok := val.(*ast.MultiAssignRef); ok {
			val = ref.Source
			if row, ok := val.(*ast.RowExpr); ok {
				args := listItems(row.Args)
				if ref.Colno < 1 || ref.Colno > len(args) {
					return fmt.Errorf("set %s: no value for column", *rt.Name)
				}
				val = args[ref.Colno-1]
			} else if ref.Colno > 1 {
				continue
			}
		}
		if err := a.bindValue(rel, &col, val); err != nil {
			return fmt.Errorf("set %s: %w", *rt.Name, err)
		}
	}
	return nil
}

func (a *analyzer) analyzeUpdate(s *ast.UpdateStmt) error {
	if err := a.bindCTEs(s.WithClause); err != nil {
		return err
	}
	sc, err := a.relationScope(s.Relations, s.FromClause, nil)
	if err != nil {
		return err
	}
	a.scope = sc
	if err := a.bindAssignments(sc.rels[0], s.TargetList); err != nil {
		return err
	}

	if s.WhereClause != nil {
		if _, err := a.typeExpr(s.WhereClause); err != nil {
			return fmt.Errorf("where: %w", err)
		}
	}
	if err := a.typeOrderLimit(s.SortClause, s.LimitCount, s.LimitOffset); err != nil {
		return err
	}
	return a.projectReturning(s.ReturningList)
}

// analyzeAlterTable types the parts of an ALTER TABLE that work on the table's
// rows, which are the ones that take parameters. Changes to the table's
// definition have nothing in them to analyze.
func (a *analyzer) analyzeAlterTable(s *ast.AlterTableStmt) error {
	if p := s.Unsupported; p != nil {
		return &sqlerr.Error{
			Message:  "parameters are not supported in this part of ALTER TABLE",
			Location: p.Location,
		}
	}
	for _, item := range listItems(s.Cmds) {
		switch cmd := item.(type) {
		case *ast.AlterTableCmd:
		case *ast.UpdateStmt:
			if err := a.analyzeUpdate(cmd); err != nil {
				return err
			}
		case *ast.DeleteStmt:
			if err := a.analyzeDelete(cmd); err != nil {
				return err
			}
		default:
			table := &ast.RangeVar{Schemaname: &s.Table.Schema, Relname: &s.Table.Name}
			sc, err := a.relationScope(&ast.List{Items: []ast.Node{table}}, nil, nil)
			if err != nil {
				return err
			}
			a.scope = sc
			if _, err := a.typeExpr(cmd); err != nil {
				return fmt.Errorf("partition: %w", err)
			}
		}
	}
	return nil
}

func (a *analyzer) analyzeDelete(s *ast.DeleteStmt) error {
	if err := a.bindCTEs(s.WithClause); err != nil {
		return err
	}
	sc, err := a.relationScope(s.Relations, s.UsingClause, s.FromClause)
	if err != nil {
		return err
	}
	a.scope = sc

	if s.WhereClause != nil {
		if _, err := a.typeExpr(s.WhereClause); err != nil {
			return fmt.Errorf("where: %w", err)
		}
	}
	if err := a.typeOrderLimit(s.SortClause, s.LimitCount, s.LimitOffset); err != nil {
		return err
	}
	return a.projectReturning(s.ReturningList)
}

// relationScope builds the scope a DML statement operates on: the relations it
// targets, whatever a USING or FROM clause joins in, and — for the engines that
// report a multi-table DELETE that way — a single FROM node.
func (a *analyzer) relationScope(relations, extra *ast.List, from ast.Node) (*scope, error) {
	sc := &scope{}
	defer a.binding(sc)()
	for _, item := range listItems(relations) {
		if err := a.appendFromItem(sc, item); err != nil {
			return nil, err
		}
	}
	for _, item := range listItems(extra) {
		if err := a.appendFromItem(sc, item); err != nil {
			return nil, err
		}
	}
	if from != nil {
		if err := a.appendFromItem(sc, from); err != nil {
			return nil, err
		}
	}
	if len(sc.rels) == 0 {
		return nil, fmt.Errorf("missing target relation")
	}
	return sc, nil
}

func insertTargets(rel scopeRel, cols *ast.List) ([]core.ClassColumn, error) {
	items := listItems(cols)
	if len(items) == 0 {
		out := make([]core.ClassColumn, 0, len(rel.cols))
		for _, col := range rel.cols {
			if !col.Hidden {
				out = append(out, col)
			}
		}
		return out, nil
	}
	out := make([]core.ClassColumn, 0, len(items))
	for _, item := range items {
		rt, ok := item.(*ast.ResTarget)
		if !ok || rt.Name == nil {
			return nil, fmt.Errorf("insert: unsupported column target %T", item)
		}
		col, ok := findColumn(rel, *rt.Name)
		if !ok {
			return nil, fmt.Errorf("unknown column %q", *rt.Name)
		}
		out = append(out, col)
	}
	return out, nil
}

// bindInsertValues types what an INSERT puts in its target columns. For an
// INSERT ... SELECT it returns the scope the query reads from.
func (a *analyzer) bindInsertValues(n ast.Node, rel scopeRel, targets []core.ClassColumn) (*scope, error) {
	if n == nil {
		return nil, nil
	}
	sel, ok := n.(*ast.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("insert: unsupported source %T", n)
	}
	// INSERT ... SELECT inserts whatever the query returns. The rows are not
	// the statement's result, but the query still holds placeholders. An
	// engine may report the VALUES list it doesn't have as an empty one.
	if len(listItems(sel.ValuesLists)) == 0 {
		if len(listItems(sel.TargetList)) == 0 && sel.Larg == nil {
			return nil, nil
		}
		sub := a.nested()
		sub.outer = nil
		sub.into = make([]exprType, len(targets))
		for i, col := range targets {
			sub.into[i] = columnType(rel, col)
		}
		if err := sub.analyzeSelect(sel); err != nil {
			return nil, err
		}
		if len(sub.columns) > len(targets) {
			return nil, fmt.Errorf("INSERT has more expressions than target columns")
		}
		return sub.scope, nil
	}
	for _, row := range listItems(sel.ValuesLists) {
		values, ok := row.(*ast.List)
		if !ok {
			continue
		}
		for i, v := range values.Items {
			var target *core.ClassColumn
			if i < len(targets) {
				target = &targets[i]
			}
			if err := a.bindValue(rel, target, v); err != nil {
				return nil, err
			}
		}
	}
	return nil, nil
}

func (a *analyzer) bindValue(rel scopeRel, target *core.ClassColumn, v ast.Node) error {
	if target != nil {
		switch value := v.(type) {
		case *ast.ParamRef:
			a.inferParam(value, columnType(rel, *target))
			return nil
		case *ast.A_Const, *ast.SetToDefault:
			return nil
		}
	}
	_, err := a.typeExpr(v)
	return err
}

func (a *analyzer) projectReturning(l *ast.List) error {
	for _, item := range listItems(l) {
		rt, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		if err := a.projectTarget(rt); err != nil {
			return err
		}
	}
	return nil
}

func findColumn(rel scopeRel, name string) (core.ClassColumn, bool) {
	for _, col := range rel.cols {
		if col.Name == name {
			return col, true
		}
	}
	return core.ClassColumn{}, false
}

func columnType(rel scopeRel, col core.ClassColumn) exprType {
	return exprType{
		typeOID:            col.TypeOID,
		expr:               col.Type,
		nullable:           !col.NotNull,
		sourceClassOID:     rel.classOID,
		sourceAttributeOID: col.AttOID,
		sourceTableAlias:   rel.alias,
	}
}

// typeOrderLimit types the ORDER BY and LIMIT ... OFFSET that SQLite accepts
// on an UPDATE or DELETE (MySQL accepts ORDER BY and LIMIT, without OFFSET).
func (a *analyzer) typeOrderLimit(sort *ast.List, count, offset ast.Node) error {
	for _, item := range listItems(sort) {
		if sb, ok := item.(*ast.SortBy); ok {
			if _, err := a.typeExpr(sb.Node); err != nil {
				return fmt.Errorf("order by: %w", err)
			}
		}
	}
	for _, n := range []ast.Node{count, offset} {
		if err := a.typeLimit(n); err != nil {
			return fmt.Errorf("limit: %w", err)
		}
	}
	return nil
}
