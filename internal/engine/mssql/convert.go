package mssql

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	tsql "github.com/sqlc-dev/teesql/ast"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

type cc struct {
	paramCount int
	// namedParams tracks the parameter each "@name" was given, by its
	// lowercased name, so repeated uses share a single parameter.
	namedParams map[string]namedParam
	// toByte maps a teesql UTF-16 code-unit offset to a byte offset in the
	// source, so Location fields agree with StmtLocation/StmtLen.
	toByte func(int) int
	// fromExprs are expressions a FROM item holds that the AST has no place
	// for, as FOR SYSTEM_TIME AS OF @t does, analyzed with the query's WHERE
	// clause so a placeholder in them is still a parameter.
	fromExprs []ast.Node
}

// loc returns a node's start offset in bytes, for the Location fields of the
// sqlc AST.
func (c *cc) loc(n any) int {
	f, ok := n.(fragmented)
	if !ok {
		return 0
	}
	off := f.Frag().StartOffset
	if c.toByte != nil {
		return c.toByte(off)
	}
	return off
}

func (c *cc) parseRangeVar(n *tsql.SchemaObjectName) *ast.RangeVar {
	name := parseTableName(n)
	rv := &ast.RangeVar{
		Relname:  &name.Name,
		Location: c.loc(n),
	}
	if name.Schema != "" {
		rv.Schemaname = &name.Schema
	}
	return rv
}

func (c *cc) convert(node tsql.Node) ast.Node {
	switch n := node.(type) {
	case *tsql.SelectStatement:
		return c.convertSelectStatement(n)
	case *tsql.InsertStatement:
		return c.convertInsertStatement(n)
	case *tsql.UpdateStatement:
		return c.convertUpdateStatement(n)
	case *tsql.DeleteStatement:
		return c.convertDeleteStatement(n)
	case *tsql.CreateTableStatement:
		return c.convertCreateTableStatement(n)
	case *tsql.DropTableStatement:
		return c.convertDropTableStatement(n)
	case *tsql.AlterTableAddTableElementStatement:
		return c.convertAlterTableAddTableElementStatement(n)
	case *tsql.AlterTableDropTableElementStatement:
		return c.convertAlterTableDropTableElementStatement(n)
	case *tsql.CreateFunctionStatement:
		return c.convertCreateFunctionStatement(n)
	case *tsql.CreateTypeUddtStatement:
		return c.convertCreateTypeUddtStatement(n)
	default:
		return todo(n)
	}
}

// convertCreateTypeUddtStatement reports CREATE TYPE name FROM base [NOT
// NULL] as the domain it is: a type standing on its base that may forbid
// NULL.
func (c *cc) convertCreateTypeUddtStatement(n *tsql.CreateTypeUddtStatement) ast.Node {
	if n.Name == nil || n.Name.BaseIdentifier == nil || n.DataType == nil {
		return todo(n)
	}
	stmt := &ast.CreateDomainStmt{
		Domainname: &ast.List{},
		TypeName:   dataTypeName(n.DataType),
	}
	if n.Name.SchemaIdentifier != nil {
		stmt.Domainname.Items = append(stmt.Domainname.Items, NewIdentifier(identifierValue(n.Name.SchemaIdentifier)))
	}
	stmt.Domainname.Items = append(stmt.Domainname.Items, NewIdentifier(identifierValue(n.Name.BaseIdentifier)))
	if n.NullableConstraint != nil && !n.NullableConstraint.Nullable {
		stmt.Constraints = &ast.List{Items: []ast.Node{&ast.Constraint{Contype: ast.ConstrTypeNotNull}}}
	}
	return stmt
}

func (c *cc) convertSelectStatement(n *tsql.SelectStatement) ast.Node {
	stmt := c.convertQueryExpression(n.QueryExpression)
	sel, ok := stmt.(*ast.SelectStmt)
	if !ok {
		return stmt
	}
	// A query's own FOR JSON or FOR XML result is a column with the name
	// SQL Server gives it, and FOR XML is ntext there.
	if qs, ok := n.QueryExpression.(*tsql.QuerySpecification); ok {
		if tn := forClauseType(qs.ForClause, true); tn != nil {
			res := sel.TargetList.Items[0].(*ast.ResTarget)
			res.Val.(*ast.TypeCast).TypeName = nullableTypeName(tn)
			if name := forClauseColumn(qs.ForClause, tn); name != "" {
				res.Name = &name
			}
		}
	}
	if with := c.convertWithClause(n.WithCtesAndXmlNamespaces); with != nil {
		sel.WithClause = with
	}
	return sel
}

func (c *cc) convertWithClause(n *tsql.WithCtesAndXmlNamespaces) *ast.WithClause {
	if n == nil || len(n.CommonTableExpressions) == 0 {
		return nil
	}
	// T-SQL has no RECURSIVE keyword: a common table expression that names
	// itself is recursive.
	with := &ast.WithClause{
		Ctes:      &ast.List{},
		Recursive: true,
		Location:  c.loc(n),
	}
	for _, cte := range n.CommonTableExpressions {
		name := identifierValue(cte.ExpressionName)
		item := &ast.CommonTableExpr{
			Ctename:  &name,
			Ctequery: c.convertQueryExpression(cte.QueryExpression),
			Location: c.loc(cte),
		}
		if len(cte.Columns) > 0 {
			item.Aliascolnames = &ast.List{}
			for _, col := range cte.Columns {
				item.Aliascolnames.Items = append(item.Aliascolnames.Items, NewIdentifier(col.Value))
			}
		}
		with.Ctes.Items = append(with.Ctes.Items, item)
	}
	return with
}

func (c *cc) convertQueryExpression(q tsql.QueryExpression) ast.Node {
	switch n := q.(type) {
	case *tsql.QuerySpecification:
		return c.convertQuerySpecification(n)
	case *tsql.BinaryQueryExpression:
		return c.convertBinaryQueryExpression(n)
	case *tsql.QueryParenthesisExpression:
		return c.convertQueryExpression(n.QueryExpression)
	default:
		return todo(q)
	}
}

func (c *cc) convertBinaryQueryExpression(n *tsql.BinaryQueryExpression) ast.Node {
	var op ast.SetOperation
	switch n.BinaryQueryExpressionType {
	case "Union":
		op = ast.Union
	case "Except":
		op = ast.Except
	case "Intersect":
		op = ast.Intersect
	default:
		return todo(n)
	}
	larg, ok := c.convertQueryExpression(n.FirstQueryExpression).(*ast.SelectStmt)
	if !ok {
		return todo(n)
	}
	rarg, ok := c.convertQueryExpression(n.SecondQueryExpression).(*ast.SelectStmt)
	if !ok {
		return todo(n)
	}
	stmt := &ast.SelectStmt{
		Op:   op,
		All:  n.All,
		Larg: larg,
		Rarg: rarg,
	}
	if n.OrderByClause != nil {
		stmt.SortClause = c.convertOrderByClause(n.OrderByClause)
	}
	return stmt
}

func (c *cc) convertQuerySpecification(n *tsql.QuerySpecification) *ast.SelectStmt {
	stmt := &ast.SelectStmt{}

	if len(n.SelectElements) > 0 {
		stmt.TargetList = &ast.List{}
		for _, elem := range n.SelectElements {
			if target := c.convertSelectElement(elem); target != nil {
				stmt.TargetList.Items = append(stmt.TargetList.Items, target)
			}
		}
	}

	outerFromExprs := c.fromExprs
	c.fromExprs = nil
	if n.FromClause != nil {
		stmt.FromClause = &ast.List{}
		for _, ref := range n.FromClause.TableReferences {
			stmt.FromClause.Items = append(stmt.FromClause.Items, c.convertTableReference(ref))
		}
	}
	fromExprs := c.fromExprs
	c.fromExprs = outerFromExprs

	if n.WhereClause != nil {
		stmt.WhereClause = c.convertBooleanExpression(n.WhereClause.SearchCondition)
	}
	if len(fromExprs) > 0 {
		if stmt.WhereClause != nil {
			fromExprs = append([]ast.Node{stmt.WhereClause}, fromExprs...)
		}
		stmt.WhereClause = &ast.BoolExpr{Boolop: ast.BoolExprTypeAnd, Args: &ast.List{Items: fromExprs}}
	}

	if n.GroupByClause != nil {
		stmt.GroupClause = &ast.List{}
		for _, spec := range n.GroupByClause.GroupingSpecifications {
			if g, ok := spec.(*tsql.ExpressionGroupingSpecification); ok {
				stmt.GroupClause.Items = append(stmt.GroupClause.Items, c.convertScalarExpression(g.Expression))
			}
		}
	}

	if n.HavingClause != nil {
		stmt.HavingClause = c.convertBooleanExpression(n.HavingClause.SearchCondition)
	}

	if n.OrderByClause != nil {
		stmt.SortClause = c.convertOrderByClause(n.OrderByClause)
	}

	// OFFSET n ROWS FETCH NEXT m ROWS ONLY
	if n.OffsetClause != nil {
		if n.OffsetClause.OffsetExpression != nil {
			stmt.LimitOffset = c.convertScalarExpression(n.OffsetClause.OffsetExpression)
		}
		if n.OffsetClause.FetchExpression != nil {
			stmt.LimitCount = c.convertScalarExpression(n.OffsetClause.FetchExpression)
		}
	}

	// TOP n; TOP n PERCENT does not translate to a row count.
	if n.TopRowFilter != nil && !n.TopRowFilter.Percent {
		stmt.LimitCount = c.convertScalarExpression(n.TopRowFilter.Expression)
	}

	if n.UniqueRowFilter == "Distinct" {
		stmt.DistinctClause = &ast.List{}
	}

	if tn := forClauseType(n.ForClause, false); tn != nil {
		return forClauseResult(stmt, tn, c.loc(n))
	}
	return stmt
}

// forClauseResult is a query with FOR JSON or FOR XML as what it returns: a
// single nullable column of the document its rows make. The query itself is
// kept as a subquery, so its placeholders and stars are still analyzed.
func forClauseResult(query *ast.SelectStmt, tn *ast.TypeName, loc int) *ast.SelectStmt {
	return &ast.SelectStmt{TargetList: &ast.List{Items: []ast.Node{&ast.ResTarget{
		Val: &ast.TypeCast{
			Arg:      &ast.SubLink{SubLinkType: ast.EXPR_SUBLINK, Subselect: query, Location: loc},
			TypeName: nullableTypeName(tn),
			Location: loc,
		},
		Location: loc,
	}}}}
}

// forClauseType is the type of the document FOR JSON or FOR XML makes, or
// nil for any other FOR clause. FOR XML without TYPE is ntext as a query's
// result but nvarchar(max) as a subquery's.
func forClauseType(fc tsql.ForClause, topLevel bool) *ast.TypeName {
	maxText := &ast.TypeName{Name: "nvarchar", Typmods: appendTypmod(nil, &ast.String{Str: "max"})}
	switch f := fc.(type) {
	case *tsql.JsonForClause:
		return maxText
	case *tsql.XmlForClause:
		for _, o := range f.Options {
			if o.OptionKind == "Type" {
				return &ast.TypeName{Name: "xml"}
			}
		}
		if topLevel {
			return &ast.TypeName{Name: "ntext"}
		}
		return maxText
	}
	return nil
}

// forClauseColumn is the name SQL Server gives the column FOR JSON or FOR
// XML returns, which XML with TYPE leaves unnamed.
func forClauseColumn(fc tsql.ForClause, tn *ast.TypeName) string {
	switch {
	case tn.Name == "xml":
		return ""
	case fc != nil:
		if _, ok := fc.(*tsql.JsonForClause); ok {
			return identifier("JSON_F52E2B61-18A1-11d1-B105-00805F49916B")
		}
		return identifier("XML_F52E2B61-18A1-11d1-B105-00805F49916B")
	}
	return ""
}

func (c *cc) convertSelectElement(elem tsql.SelectElement) ast.Node {
	switch e := elem.(type) {
	case *tsql.SelectScalarExpression:
		res := &ast.ResTarget{
			Val:      c.convertScalarExpression(e.Expression),
			Location: c.loc(e),
		}
		if name := columnAlias(e.ColumnName); name != "" {
			res.Name = &name
		}
		return res
	case *tsql.SelectStarExpression:
		fields := &ast.List{}
		if e.Qualifier != nil {
			for _, id := range e.Qualifier.Identifiers {
				fields.Items = append(fields.Items, NewIdentifier(id.Value))
			}
		}
		fields.Items = append(fields.Items, &ast.A_Star{})
		return &ast.ResTarget{
			Val: &ast.ColumnRef{
				Fields:   fields,
				Location: c.loc(e),
			},
			Location: c.loc(e),
		}
	default:
		return &ast.ResTarget{
			Val:      todo(elem),
			Location: c.loc(elem),
		}
	}
}

func columnAlias(n *tsql.IdentifierOrValueExpression) string {
	if n == nil {
		return ""
	}
	if n.Identifier != nil {
		return identifierValue(n.Identifier)
	}
	if n.Value != "" {
		return identifier(n.Value)
	}
	return ""
}

func (c *cc) convertOrderByClause(n *tsql.OrderByClause) *ast.List {
	list := &ast.List{}
	for _, elem := range n.OrderByElements {
		sortBy := &ast.SortBy{
			Node:     c.convertScalarExpression(elem.Expression),
			Location: c.loc(elem),
		}
		switch elem.SortOrder {
		case "Descending":
			sortBy.SortbyDir = ast.SortByDirDesc
		case "Ascending":
			sortBy.SortbyDir = ast.SortByDirAsc
		default:
			sortBy.SortbyDir = ast.SortByDirDefault
		}
		list.Items = append(list.Items, sortBy)
	}
	return list
}

func (c *cc) convertTableReference(ref tsql.TableReference) ast.Node {
	switch t := ref.(type) {
	case *tsql.NamedTableReference:
		rv := c.parseRangeVar(t.SchemaObject)
		if t.Alias != nil {
			alias := identifierValue(t.Alias)
			rv.Alias = &ast.Alias{Aliasname: &alias}
		}
		// The times of FOR SYSTEM_TIME are the datetime2 SQL Server takes.
		if tc := t.TemporalClause; tc != nil {
			for _, e := range []tsql.ScalarExpression{tc.StartTime, tc.EndTime} {
				if e != nil {
					c.fromExprs = append(c.fromExprs, &ast.TypeCast{Arg: c.convertScalarExpression(e), TypeName: typeName("datetime2", 7)})
				}
			}
		}
		// TABLESAMPLE takes a percentage as a float and a count of rows
		// or a REPEATABLE seed as a bigint.
		if ts := t.TableSampleClause; ts != nil {
			size := "float"
			if ts.TableSampleClauseOption == "Rows" {
				size = "bigint"
			}
			for _, e := range []struct {
				expr tsql.ScalarExpression
				typ  string
			}{{ts.SampleNumber, size}, {ts.RepeatSeed, "bigint"}} {
				if e.expr != nil {
					c.fromExprs = append(c.fromExprs, &ast.TypeCast{Arg: c.convertScalarExpression(e.expr), TypeName: &ast.TypeName{Name: e.typ}})
				}
			}
		}
		return rv
	case *tsql.QueryDerivedTable:
		sub := &ast.RangeSubselect{
			Subquery: c.convertQueryExpression(t.QueryExpression),
		}
		if t.Alias != nil {
			alias := identifierValue(t.Alias)
			sub.Alias = &ast.Alias{Aliasname: &alias}
		}
		return sub
	case *tsql.InlineDerivedTable:
		return c.convertInlineDerivedTable(t)
	case *tsql.QualifiedJoin:
		join := &ast.JoinExpr{
			Larg: c.convertTableReference(t.FirstTableReference),
			Rarg: c.convertTableReference(t.SecondTableReference),
		}
		switch t.QualifiedJoinType {
		case "LeftOuter":
			join.Jointype = ast.JoinTypeLeft
		case "RightOuter":
			join.Jointype = ast.JoinTypeRight
		case "FullOuter":
			join.Jointype = ast.JoinTypeFull
		default:
			join.Jointype = ast.JoinTypeInner
		}
		if t.SearchCondition != nil {
			join.Quals = c.convertBooleanExpression(t.SearchCondition)
		}
		return join
	case *tsql.UnqualifiedJoin:
		// APPLY is a lateral join: its right side may refer to the left,
		// which the analyzer allows for every FROM item bound after another.
		// OUTER APPLY keeps unmatched left rows, as a left join does.
		join := &ast.JoinExpr{
			Larg: c.convertTableReference(t.FirstTableReference),
			Rarg: c.convertTableReference(t.SecondTableReference),
		}
		switch t.UnqualifiedJoinType {
		case "CrossJoin", "CrossApply":
			join.Jointype = ast.JoinTypeInner
		case "OuterApply":
			join.Jointype = ast.JoinTypeLeft
		default:
			return todo(ref)
		}
		return join
	case *tsql.OpenJsonTableReference:
		return c.convertOpenJson(t)
	case *tsql.GlobalFunctionTableReference:
		return c.convertGlobalFunctionTableReference(t)
	case *tsql.SchemaObjectFunctionTableReference:
		if t.SchemaObject == nil || t.SchemaObject.BaseIdentifier == nil {
			return todo(t)
		}
		return c.rangeFunction(t, identifierValue(t.SchemaObject.BaseIdentifier), t.Parameters, t.Alias, nil)
	case *tsql.PivotedTableReference:
		return c.convertPivot(t)
	case *tsql.UnpivotedTableReference:
		return c.convertUnpivot(t)
	default:
		return todo(ref)
	}
}

// convertPivot converts PIVOT. Its columns depend on those of its source,
// which only the analyzer knows, so it is passed on rather than rewritten
// as the grouped query it stands for.
func (c *cc) convertPivot(n *tsql.PivotedTableReference) ast.Node {
	if n.AggregateFunctionIdentifier == nil || len(n.AggregateFunctionIdentifier.Identifiers) == 0 || n.PivotColumn == nil {
		return todo(n)
	}
	ids := n.AggregateFunctionIdentifier.Identifiers
	agg := &ast.FuncCall{
		Funcname: &ast.List{Items: []ast.Node{&ast.String{Str: identifierValue(ids[len(ids)-1])}}},
		Args:     &ast.List{},
		Location: c.loc(n),
	}
	for _, col := range n.ValueColumns {
		agg.Args.Items = append(agg.Args.Items, c.convertColumnReference(col))
	}
	p := &ast.RangePivot{
		Source:    c.convertTableReference(n.TableReference),
		Aggregate: agg,
		ForColumn: columnName(n.PivotColumn),
		InList:    &ast.List{},
	}
	for _, id := range n.InColumns {
		p.InList.Items = append(p.InList.Items, NewIdentifier(id.Value))
	}
	if n.Alias != nil {
		alias := identifierValue(n.Alias)
		p.Alias = &ast.Alias{Aliasname: &alias}
	}
	return p
}

// convertUnpivot converts UNPIVOT, which, as PIVOT, keeps the columns of
// its source the analyzer knows.
func (c *cc) convertUnpivot(n *tsql.UnpivotedTableReference) ast.Node {
	p := &ast.RangePivot{
		Source:      c.convertTableReference(n.TableReference),
		Unpivot:     true,
		ValueColumn: identifierValue(n.ValueColumn),
		ForColumn:   identifierValue(n.PivotColumn),
		ForType:     typeName("nvarchar", 128),
		InList:      &ast.List{},
	}
	for _, col := range n.InColumns {
		p.InList.Items = append(p.InList.Items, &ast.String{Str: columnName(col)})
	}
	if n.Alias != nil {
		alias := identifierValue(n.Alias)
		p.Alias = &ast.Alias{Aliasname: &alias}
	}
	return p
}

// columnName is the name a column reference ends in.
func columnName(n *tsql.ColumnReferenceExpression) string {
	if n == nil || n.MultiPartIdentifier == nil || len(n.MultiPartIdentifier.Identifiers) == 0 {
		return ""
	}
	ids := n.MultiPartIdentifier.Identifiers
	return identifierValue(ids[len(ids)-1])
}

// convertInlineDerivedTable converts (VALUES ...) AS v(a, b) to the
// subquery it stands for, its rows selected one after another with UNION
// ALL, so the relation's columns are typed from its first row.
func (c *cc) convertInlineDerivedTable(n *tsql.InlineDerivedTable) ast.Node {
	var query *ast.SelectStmt
	for _, row := range n.RowValues {
		sel := &ast.SelectStmt{TargetList: &ast.List{}}
		for _, val := range row.ColumnValues {
			sel.TargetList.Items = append(sel.TargetList.Items, &ast.ResTarget{
				Val:      c.convertScalarExpression(val),
				Location: c.loc(val),
			})
		}
		if query == nil {
			query = sel
			continue
		}
		query = &ast.SelectStmt{Op: ast.Union, All: true, Larg: query, Rarg: sel}
	}
	if query == nil {
		return todo(n)
	}
	sub := &ast.RangeSubselect{Subquery: query}
	if n.Alias != nil {
		alias := identifierValue(n.Alias)
		sub.Alias = &ast.Alias{Aliasname: &alias, Colnames: &ast.List{}}
		for _, col := range n.Columns {
			sub.Alias.Colnames.Items = append(sub.Alias.Colnames.Items, NewIdentifier(col.Value))
		}
	}
	return sub
}

// rangeFunction is a call in FROM to a function returning rows of the
// columns defs declares, or of its own columns when there are none.
func (c *cc) rangeFunction(n tsql.Node, name string, args []tsql.ScalarExpression, alias *tsql.Identifier, defs []ast.Node) *ast.RangeFunction {
	call := &ast.FuncCall{
		Funcname: &ast.List{Items: []ast.Node{&ast.String{Str: name}}},
		Location: c.loc(n),
	}
	for _, arg := range args {
		if call.Args == nil {
			call.Args = &ast.List{}
		}
		call.Args.Items = append(call.Args.Items, c.convertScalarExpression(arg))
	}
	rf := &ast.RangeFunction{
		Functions: &ast.List{Items: []ast.Node{&ast.List{Items: []ast.Node{call}}}},
	}
	if len(defs) > 0 {
		rf.Coldeflist = &ast.List{Items: defs}
	}
	if alias != nil {
		name := identifierValue(alias)
		rf.Alias = &ast.Alias{Aliasname: &name}
	}
	return rf
}

// convertOpenJson converts OPENJSON, whose rows are the key, value and type
// of each JSON element, or the columns its WITH clause declares.
func (c *cc) convertOpenJson(n *tsql.OpenJsonTableReference) ast.Node {
	args := []tsql.ScalarExpression{n.Variable}
	if n.RowPattern != nil {
		args = append(args, n.RowPattern)
	}
	var defs []ast.Node
	if len(n.SchemaDeclarationItems) == 0 {
		defs = []ast.Node{
			&ast.ColumnDef{Colname: "key", TypeName: typeName("nvarchar", 4000), IsNotNull: true},
			&ast.ColumnDef{Colname: "value", TypeName: &ast.TypeName{Name: "nvarchar", Typmods: appendTypmod(nil, &ast.String{Str: "max"})}},
			&ast.ColumnDef{Colname: "type", TypeName: &ast.TypeName{Name: "tinyint"}, IsNotNull: true},
		}
	}
	for _, item := range n.SchemaDeclarationItems {
		if item.ColumnDefinition == nil {
			continue
		}
		defs = append(defs, &ast.ColumnDef{
			Colname:  identifierValue(item.ColumnDefinition.ColumnIdentifier),
			TypeName: dataTypeName(item.ColumnDefinition.DataType),
		})
	}
	return c.rangeFunction(n, "openjson", args, n.Alias, defs)
}

// convertGlobalFunctionTableReference converts STRING_SPLIT and
// GENERATE_SERIES. Each returns a value of its seeded result type, and
// STRING_SPLIT with enable_ordinal set adds the ordinal of each.
func (c *cc) convertGlobalFunctionTableReference(n *tsql.GlobalFunctionTableReference) ast.Node {
	name := identifierValue(n.Name)
	defs := []ast.Node{&ast.ColumnDef{Colname: "value"}}
	switch name {
	case "string_split":
		if len(n.Parameters) == 3 {
			defs = append(defs, &ast.ColumnDef{Colname: "ordinal", TypeName: &ast.TypeName{Name: "bigint"}, IsNotNull: true})
		}
	case "generate_series":
	default:
		return todo(n)
	}
	return c.rangeFunction(n, name, n.Parameters, n.Alias, defs)
}

func typeName(name string, length int64) *ast.TypeName {
	return &ast.TypeName{Name: name, Typmods: appendTypmod(nil, &ast.A_Const{Val: &ast.Integer{Ival: length}})}
}

func (c *cc) convertBooleanExpression(expr tsql.BooleanExpression) ast.Node {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *tsql.BooleanComparisonExpression:
		return &ast.A_Expr{
			Kind: ast.A_Expr_Kind_OP,
			Name: &ast.List{
				Items: []ast.Node{&ast.String{Str: comparisonOperator(e.ComparisonType)}},
			},
			Lexpr:    c.convertScalarExpression(e.FirstExpression),
			Rexpr:    c.convertScalarExpression(e.SecondExpression),
			Location: c.loc(e),
		}
	case *tsql.BooleanBinaryExpression:
		boolop := ast.BoolExprTypeAnd
		if e.BinaryExpressionType == "Or" {
			boolop = ast.BoolExprTypeOr
		}
		return &ast.BoolExpr{
			Boolop: boolop,
			Args: &ast.List{
				Items: []ast.Node{
					c.convertBooleanExpression(e.FirstExpression),
					c.convertBooleanExpression(e.SecondExpression),
				},
			},
			Location: c.loc(e),
		}
	case *tsql.BooleanNotExpression:
		return &ast.BoolExpr{
			Boolop: ast.BoolExprTypeNot,
			Args: &ast.List{
				Items: []ast.Node{c.convertBooleanExpression(e.Expression)},
			},
			Location: c.loc(e),
		}
	case *tsql.BooleanParenthesisExpression:
		return c.convertBooleanExpression(e.Expression)
	case *tsql.BooleanIsNullExpression:
		test := ast.NullTestTypeIsNull
		if e.IsNot {
			test = ast.NullTestTypeIsNotNull
		}
		return &ast.NullTest{
			Arg:          c.convertScalarExpression(e.Expression),
			Nulltesttype: test,
			Location:     c.loc(e),
		}
	case *tsql.BooleanTernaryExpression:
		return &ast.BetweenExpr{
			Expr:     c.convertScalarExpression(e.FirstExpression),
			Left:     c.convertScalarExpression(e.SecondExpression),
			Right:    c.convertScalarExpression(e.ThirdExpression),
			Not:      e.TernaryExpressionType == "NotBetween",
			Location: c.loc(e),
		}
	case *tsql.BooleanInExpression:
		in := &ast.In{
			Expr:     c.convertScalarExpression(e.Expression),
			Not:      e.NotDefined,
			Location: c.loc(e),
		}
		for _, item := range e.Values {
			in.List = append(in.List, c.convertScalarExpression(item))
		}
		if e.Subquery != nil {
			in.Sel = c.convertQueryExpression(e.Subquery)
		}
		return in
	case *tsql.BooleanLikeExpression:
		op := "~~"
		if e.NotDefined {
			op = "!~~"
		}
		return &ast.A_Expr{
			Kind: ast.A_Expr_Kind_OP,
			Name: &ast.List{
				Items: []ast.Node{&ast.String{Str: op}},
			},
			Lexpr:    c.convertScalarExpression(e.FirstExpression),
			Rexpr:    c.convertScalarExpression(e.SecondExpression),
			Location: c.loc(e),
		}
	case *tsql.ExistsPredicate:
		return &ast.SubLink{
			SubLinkType: ast.EXISTS_SUBLINK,
			Subselect:   c.convertQueryExpression(e.Subquery),
			Location:    c.loc(e),
		}
	case *tsql.BooleanScalarPlaceholder:
		return c.convertScalarExpression(e.Scalar)
	case *tsql.FullTextPredicate:
		// CONTAINS and FREETEXT are the predicates the dialect seeds under
		// their names, over their search condition and language term.
		call := &ast.FuncCall{
			Funcname: &ast.List{Items: []ast.Node{&ast.String{Str: identifier(e.FullTextFunctionType)}}},
			Args:     &ast.List{Items: []ast.Node{c.convertScalarExpression(e.Value)}},
			Location: c.loc(e),
		}
		if e.LanguageTerm != nil {
			call.Args.Items = append(call.Args.Items, c.convertScalarExpression(e.LanguageTerm))
		}
		return call
	default:
		return todo(expr)
	}
}

func comparisonOperator(comparisonType string) string {
	switch comparisonType {
	case "Equals":
		return "="
	case "NotEqualToBrackets", "NotEqualToExclamation":
		return "<>"
	case "GreaterThan":
		return ">"
	case "LessThan":
		return "<"
	case "GreaterThanOrEqualTo", "NotLessThan":
		return ">="
	case "LessThanOrEqualTo", "NotGreaterThan":
		return "<="
	default:
		return "="
	}
}

func (c *cc) convertScalarExpression(expr tsql.ScalarExpression) ast.Node {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *tsql.ColumnReferenceExpression:
		return c.convertColumnReference(e)
	case *tsql.VariableReference:
		return c.convertVariableReference(e)
	case *tsql.IntegerLiteral:
		ival, err := strconv.ParseInt(e.Value, 10, 64)
		if err != nil || ival > math.MaxInt32 {
			return c.numericLiteral(e.Value, e)
		}
		return &ast.A_Const{
			Val:      &ast.Integer{Ival: ival},
			Location: c.loc(e),
		}
	case *tsql.NumericLiteral:
		return c.numericLiteral(e.Value, e)
	case *tsql.RealLiteral:
		return &ast.A_Const{
			Val:      &ast.Float{Str: e.Value},
			Location: c.loc(e),
		}
	case *tsql.MoneyLiteral:
		return &ast.A_Const{
			Val:      &ast.Float{Str: e.Value},
			Location: c.loc(e),
		}
	case *tsql.StringLiteral:
		lit := &ast.A_Const{
			Val:      &ast.String{Str: e.Value},
			Location: c.loc(e),
		}
		// N'...' is an nvarchar as long as the string, and at least 1.
		if e.IsNational {
			return &ast.TypeCast{Arg: lit, TypeName: typeName("nvarchar", max(1, int64(len(utf16.Encode([]rune(e.Value)))))), Location: c.loc(e)}
		}
		return lit
	case *tsql.NullLiteral:
		return &ast.A_Const{
			Val:      &ast.Null{},
			Location: c.loc(e),
		}
	case *tsql.BinaryExpression:
		return &ast.A_Expr{
			Kind: ast.A_Expr_Kind_OP,
			Name: &ast.List{
				Items: []ast.Node{&ast.String{Str: binaryOperator(e.BinaryExpressionType)}},
			},
			Lexpr:    c.convertScalarExpression(e.FirstExpression),
			Rexpr:    c.convertScalarExpression(e.SecondExpression),
			Location: c.loc(e),
		}
	case *tsql.UnaryExpression:
		switch e.UnaryExpressionType {
		case "Positive":
			return c.convertScalarExpression(e.Expression)
		case "BitwiseNot":
			return &ast.A_Expr{
				Kind: ast.A_Expr_Kind_OP,
				Name: &ast.List{
					Items: []ast.Node{&ast.String{Str: "~"}},
				},
				Rexpr:    c.convertScalarExpression(e.Expression),
				Location: c.loc(e),
			}
		default: // Negative
			return &ast.A_Expr{
				Kind: ast.A_Expr_Kind_OP,
				Name: &ast.List{
					Items: []ast.Node{&ast.String{Str: "-"}},
				},
				Rexpr:    c.convertScalarExpression(e.Expression),
				Location: c.loc(e),
			}
		}
	case *tsql.ParenthesisExpression:
		return c.convertScalarExpression(e.Expression)
	case *tsql.FunctionCall:
		return c.convertFunctionCall(e)
	case *tsql.CastCall:
		return &ast.TypeCast{
			Arg:      c.convertScalarExpression(e.Parameter),
			TypeName: dataTypeName(e.DataType),
			Location: c.loc(e),
		}
	case *tsql.TryCastCall:
		return c.tryCast(e.Parameter, e.DataType, e)
	case *tsql.ParseCall:
		return c.parseCall(e.StringValue, e.Culture, e.DataType, false, e)
	case *tsql.TryParseCall:
		return c.parseCall(e.StringValue, e.Culture, e.DataType, true, e)
	case *tsql.ConvertCall:
		return &ast.TypeCast{
			Arg:      c.convertScalarExpression(e.Parameter),
			TypeName: dataTypeName(e.DataType),
			Location: c.loc(e),
		}
	case *tsql.TryConvertCall:
		return c.tryCast(e.Parameter, e.DataType, e)
	case *tsql.CoalesceExpression:
		coalesce := &ast.CoalesceExpr{
			Args:     &ast.List{},
			Location: c.loc(e),
		}
		for _, arg := range e.Expressions {
			coalesce.Args.Items = append(coalesce.Args.Items, c.convertScalarExpression(arg))
		}
		return coalesce
	case *tsql.NullIfExpression:
		return &ast.FuncCall{
			Funcname: &ast.List{
				Items: []ast.Node{&ast.String{Str: "nullif"}},
			},
			Args: &ast.List{
				Items: []ast.Node{
					c.convertScalarExpression(e.FirstExpression),
					c.convertScalarExpression(e.SecondExpression),
				},
			},
			Location: c.loc(e),
		}
	case *tsql.IIfCall:
		return &ast.CaseExpr{
			Args: &ast.List{
				Items: []ast.Node{
					&ast.CaseWhen{
						Expr:   c.convertBooleanExpression(e.Predicate),
						Result: c.convertScalarExpression(e.ThenExpression),
					},
				},
			},
			Defresult: c.convertScalarExpression(e.ElseExpression),
			Location:  c.loc(e),
		}
	case *tsql.SearchedCaseExpression:
		caseExpr := &ast.CaseExpr{
			Args:     &ast.List{},
			Location: c.loc(e),
		}
		for _, when := range e.WhenClauses {
			caseExpr.Args.Items = append(caseExpr.Args.Items, &ast.CaseWhen{
				Expr:   c.convertBooleanExpression(when.WhenExpression),
				Result: c.convertScalarExpression(when.ThenExpression),
			})
		}
		if e.ElseExpression != nil {
			caseExpr.Defresult = c.convertScalarExpression(e.ElseExpression)
		}
		return caseExpr
	case *tsql.SimpleCaseExpression:
		caseExpr := &ast.CaseExpr{
			Arg:      c.convertScalarExpression(e.InputExpression),
			Args:     &ast.List{},
			Location: c.loc(e),
		}
		for _, when := range e.WhenClauses {
			caseExpr.Args.Items = append(caseExpr.Args.Items, &ast.CaseWhen{
				Expr:   c.convertScalarExpression(when.WhenExpression),
				Result: c.convertScalarExpression(when.ThenExpression),
			})
		}
		if e.ElseExpression != nil {
			caseExpr.Defresult = c.convertScalarExpression(e.ElseExpression)
		}
		return caseExpr
	case *tsql.ScalarSubquery:
		return &ast.SubLink{
			SubLinkType: ast.EXPR_SUBLINK,
			Subselect:   c.convertQueryExpression(e.QueryExpression),
			Location:    c.loc(e),
		}
	case *tsql.GlobalVariableExpression:
		// @@ROWCOUNT and its relatives are typed as the functions the
		// dialect seeds under their names.
		return &ast.FuncCall{
			Funcname: &ast.List{
				Items: []ast.Node{&ast.String{Str: identifier(e.Name)}},
			},
			Location: c.loc(e),
		}
	case *tsql.ParameterlessCall:
		return &ast.FuncCall{
			Funcname: &ast.List{
				Items: []ast.Node{&ast.String{Str: identifier(e.ParameterlessCallType)}},
			},
			Location: c.loc(e),
		}
	default:
		return todo(expr)
	}
}

// tryCast models the result type of TRY_CAST and TRY_CONVERT. The source SQL
// is unchanged; a TRY_CONVERT style affects parsing, not the result type.
// Failed conversions can yield NULL, so results from non-parameter operands
// are nullable. A placeholder is typed by the cast as it is by CAST.
func (c *cc) tryCast(arg tsql.ScalarExpression, dataType tsql.DataTypeReference, n tsql.Node) ast.Node {
	return &ast.TypeCast{
		Arg:      c.convertScalarExpression(arg),
		TypeName: tryTypeName(arg, dataType),
		Location: c.loc(n),
	}
}

// tryTypeName is the type a TRY_ conversion of arg yields: nullable, unless
// arg is a placeholder, which the conversion types as CAST does.
func tryTypeName(arg tsql.ScalarExpression, dataType tsql.DataTypeReference) *ast.TypeName {
	if _, ok := arg.(*tsql.VariableReference); ok {
		return dataTypeName(dataType)
	}
	return nullableTypeName(dataTypeName(dataType))
}

func nullableTypeName(tn *ast.TypeName) *ast.TypeName {
	if t := core.TypeExprOfTypeName(tn); t != nil {
		return &ast.TypeName{Spelling: "Nullable(" + t.String() + ")"}
	}
	return tn
}

// parseCall converts PARSE and TRY_PARSE, which convert a string as CAST
// and TRY_CAST do. What they convert is a string, so a placeholder there is
// the nvarchar(4000) SQL Server takes it as. A culture is passed through a
// call, so a placeholder given for it is still a parameter of the query.
func (c *cc) parseCall(value, culture tsql.ScalarExpression, dataType tsql.DataTypeReference, try bool, n tsql.Node) ast.Node {
	tn := dataTypeName(dataType)
	if try {
		tn = nullableTypeName(tn)
	}
	arg := c.convertScalarExpression(value)
	if _, ok := value.(*tsql.VariableReference); ok {
		arg = &ast.TypeCast{Arg: arg, TypeName: typeName("nvarchar", 4000), Location: c.loc(value)}
	}
	if culture != nil {
		arg = &ast.FuncCall{
			Funcname: &ast.List{Items: []ast.Node{&ast.String{Str: "parse"}}},
			Args:     &ast.List{Items: []ast.Node{arg, c.convertScalarExpression(culture)}},
			Location: c.loc(n),
		}
	}
	return &ast.TypeCast{Arg: arg, TypeName: tn, Location: c.loc(n)}
}

func binaryOperator(binaryExpressionType string) string {
	switch binaryExpressionType {
	case "Add":
		return "+"
	case "Subtract":
		return "-"
	case "Multiply":
		return "*"
	case "Divide":
		return "/"
	case "Modulo":
		return "%"
	case "BitwiseAnd":
		return "&"
	case "BitwiseOr":
		return "|"
	case "BitwiseXor":
		return "^"
	default:
		return "+"
	}
}

func (c *cc) convertColumnReference(n *tsql.ColumnReferenceExpression) *ast.ColumnRef {
	fields := &ast.List{}
	if n.MultiPartIdentifier != nil {
		for _, id := range n.MultiPartIdentifier.Identifiers {
			fields.Items = append(fields.Items, NewIdentifier(id.Value))
		}
	}
	if n.ColumnType == "Wildcard" {
		fields.Items = append(fields.Items, &ast.A_Star{})
	}
	return &ast.ColumnRef{
		Fields:   fields,
		Location: c.loc(n),
	}
}

// convertVariableReference converts an "@name" query parameter. Repeated uses
// of a name share a single parameter number. SQL Server compares variable
// names without regard to case, so @Name and @name are one parameter, bound
// by the spelling of its first use.
func (c *cc) convertVariableReference(n *tsql.VariableReference) ast.Node {
	name := strings.TrimPrefix(n.Name, "@")
	key := strings.ToLower(name)
	param, ok := c.namedParams[key]
	if !ok {
		c.paramCount++
		param = namedParam{number: c.paramCount, name: name}
		if c.namedParams == nil {
			c.namedParams = map[string]namedParam{}
		}
		c.namedParams[key] = param
	}
	return &ast.ParamRef{
		Number:   param.number,
		Name:     param.name,
		Location: c.loc(n),
	}
}

// namedParam is the number an @name parameter was given and the spelling
// of the name at its first use.
type namedParam struct {
	number int
	name   string
}

func (c *cc) convertFunctionCall(n *tsql.FunctionCall) *ast.FuncCall {
	fc := &ast.FuncCall{
		Funcname: &ast.List{
			Items: []ast.Node{&ast.String{Str: identifierValue(n.FunctionName)}},
		},
		Location:    c.loc(n),
		AggDistinct: n.UniqueRowFilter == "Distinct",
	}

	for _, param := range n.Parameters {
		// COUNT(*) and friends carry the star as a wildcard column reference.
		if col, ok := param.(*tsql.ColumnReferenceExpression); ok && col.ColumnType == "Wildcard" && col.MultiPartIdentifier == nil {
			fc.AggStar = true
			continue
		}
		if fc.Args == nil {
			fc.Args = &ast.List{}
		}
		fc.Args.Items = append(fc.Args.Items, c.convertScalarExpression(param))
	}

	if n.OverClause != nil {
		fc.Over = &ast.WindowDef{Location: c.loc(n.OverClause)}
		if len(n.OverClause.Partitions) > 0 {
			fc.Over.PartitionClause = &ast.List{}
			for _, p := range n.OverClause.Partitions {
				fc.Over.PartitionClause.Items = append(fc.Over.PartitionClause.Items, c.convertScalarExpression(p))
			}
		}
		if n.OverClause.OrderByClause != nil {
			fc.Over.OrderClause = c.convertOrderByClause(n.OverClause.OrderByClause)
		}
	}

	return fc
}

// convertOutputClause converts an OUTPUT clause to a returning list. The
// dialect names INSERTED and DELETED as the target's aliases there, so the
// qualifiers are kept, and a star they qualify expands to columns they
// qualify too.
func (c *cc) convertOutputClause(n *tsql.OutputClause) *ast.List {
	if n == nil || len(n.SelectColumns) == 0 {
		return nil
	}
	list := &ast.List{}
	for _, elem := range n.SelectColumns {
		list.Items = append(list.Items, c.convertSelectElement(elem))
	}
	return list
}

func (c *cc) convertInsertStatement(n *tsql.InsertStatement) ast.Node {
	if n.InsertSpecification == nil {
		return todo(n)
	}
	spec := n.InsertSpecification

	target, ok := spec.Target.(*tsql.NamedTableReference)
	if !ok {
		return todo(n)
	}

	stmt := &ast.InsertStmt{
		Relation:   c.parseRangeVar(target.SchemaObject),
		WithClause: c.convertWithClause(n.WithCtesAndXmlNamespaces),
	}

	if len(spec.Columns) > 0 {
		stmt.Cols = &ast.List{}
		for _, col := range spec.Columns {
			if col.MultiPartIdentifier == nil || len(col.MultiPartIdentifier.Identifiers) == 0 {
				continue
			}
			ids := col.MultiPartIdentifier.Identifiers
			name := identifierValue(ids[len(ids)-1])
			stmt.Cols.Items = append(stmt.Cols.Items, &ast.ResTarget{
				Name:     &name,
				Location: c.loc(col),
			})
		}
	}

	switch src := spec.InsertSource.(type) {
	case *tsql.ValuesInsertSource:
		if !src.IsDefaultValues {
			sel := &ast.SelectStmt{
				ValuesLists: &ast.List{},
			}
			for _, row := range src.RowValues {
				rowList := &ast.List{}
				for _, val := range row.ColumnValues {
					rowList.Items = append(rowList.Items, c.convertScalarExpression(val))
				}
				sel.ValuesLists.Items = append(sel.ValuesLists.Items, rowList)
			}
			stmt.SelectStmt = sel
		}
	case *tsql.SelectInsertSource:
		stmt.SelectStmt = c.convertQueryExpression(src.Select)
	}

	if returning := c.convertOutputClause(spec.OutputClause); returning != nil {
		stmt.ReturningList = returning
	}

	return stmt
}

func (c *cc) convertUpdateStatement(n *tsql.UpdateStatement) ast.Node {
	if n.UpdateSpecification == nil {
		return todo(n)
	}
	spec := n.UpdateSpecification

	target, ok := spec.Target.(*tsql.NamedTableReference)
	if !ok {
		return todo(n)
	}

	rv, fromItems, quals := c.dmlTargetAndFrom(target, spec.FromClause)
	stmt := &ast.UpdateStmt{
		Relations: &ast.List{
			Items: []ast.Node{rv},
		},
		TargetList:    &ast.List{},
		FromClause:    &ast.List{Items: fromItems},
		ReturningList: &ast.List{},
		WithClause:    c.convertWithClause(n.WithCtesAndXmlNamespaces),
	}

	for _, sc := range spec.SetClauses {
		assign, ok := sc.(*tsql.AssignmentSetClause)
		if !ok || assign.Column == nil {
			continue
		}
		ids := assign.Column.MultiPartIdentifier
		if ids == nil || len(ids.Identifiers) == 0 {
			continue
		}
		name := identifierValue(ids.Identifiers[len(ids.Identifiers)-1])
		stmt.TargetList.Items = append(stmt.TargetList.Items, &ast.ResTarget{
			Name:     &name,
			Val:      c.convertScalarExpression(assign.NewValue),
			Location: c.loc(assign),
		})
	}

	if spec.WhereClause != nil {
		stmt.WhereClause = c.convertBooleanExpression(spec.WhereClause.SearchCondition)
	}
	stmt.WhereClause = andQuals(stmt.WhereClause, quals)

	if returning := c.convertOutputClause(spec.OutputClause); returning != nil {
		stmt.ReturningList = returning
	}

	return stmt
}

func (c *cc) convertDeleteStatement(n *tsql.DeleteStatement) ast.Node {
	if n.DeleteSpecification == nil {
		return todo(n)
	}
	spec := n.DeleteSpecification

	target, ok := spec.Target.(*tsql.NamedTableReference)
	if !ok {
		return todo(n)
	}

	rv, fromItems, quals := c.dmlTargetAndFrom(target, spec.FromClause)
	stmt := &ast.DeleteStmt{
		Relations: &ast.List{
			Items: []ast.Node{rv},
		},
		ReturningList: &ast.List{},
		WithClause:    c.convertWithClause(n.WithCtesAndXmlNamespaces),
	}
	if len(fromItems) > 0 {
		stmt.FromClause = &ast.List{Items: fromItems}
	}

	if spec.WhereClause != nil {
		stmt.WhereClause = c.convertBooleanExpression(spec.WhereClause.SearchCondition)
	}
	stmt.WhereClause = andQuals(stmt.WhereClause, quals)

	if returning := c.convertOutputClause(spec.OutputClause); returning != nil {
		stmt.ReturningList = returning
	}

	return stmt
}

// dmlTargetAndFrom resolves an UPDATE or DELETE statement's target against
// its FROM clause. T-SQL names the target by the alias the FROM clause gives
// it — "UPDATE a SET ... FROM authors a" — so a target matching a FROM
// relation becomes that relation, removed from the returned FROM items. The
// ON conditions of inner joins dissolved by the removal are returned as
// extra WHERE conditions.
func (c *cc) dmlTargetAndFrom(target *tsql.NamedTableReference, from *tsql.FromClause) (*ast.RangeVar, []ast.Node, []ast.Node) {
	rv := c.parseRangeVar(target.SchemaObject)
	if target.Alias != nil {
		alias := identifierValue(target.Alias)
		rv.Alias = &ast.Alias{Aliasname: &alias}
	}
	var items []ast.Node
	if from != nil {
		for _, ref := range from.TableReferences {
			items = append(items, c.convertTableReference(ref))
		}
	}
	if rv.Schemaname == nil && rv.Alias == nil && rv.Relname != nil {
		for i, item := range items {
			found, remaining, quals := extractTarget(item, *rv.Relname)
			if found == nil {
				continue
			}
			if remaining == nil {
				items = append(items[:i], items[i+1:]...)
			} else {
				items[i] = remaining
			}
			return found, items, quals
		}
	}
	return rv, items, nil
}

// extractTarget removes the relation named name — by alias, or by table name
// when unaliased — from a FROM item. It returns the extracted relation, what
// remains of the item (nil when the relation was the whole item), and the ON
// conditions of any inner join dissolved by the removal. Relations under an
// outer join are left alone: pulling one out would change the join's meaning.
func extractTarget(item ast.Node, name string) (*ast.RangeVar, ast.Node, []ast.Node) {
	switch v := item.(type) {
	case *ast.RangeVar:
		if rangeVarNamed(v, name) {
			return v, nil, nil
		}
	case *ast.JoinExpr:
		if v.Jointype != ast.JoinTypeInner {
			return nil, item, nil
		}
		if found, remaining, quals := extractTarget(v.Larg, name); found != nil {
			if remaining == nil {
				if v.Quals != nil {
					quals = append(quals, v.Quals)
				}
				return found, v.Rarg, quals
			}
			v.Larg = remaining
			return found, v, quals
		}
		if found, remaining, quals := extractTarget(v.Rarg, name); found != nil {
			if remaining == nil {
				if v.Quals != nil {
					quals = append(quals, v.Quals)
				}
				return found, v.Larg, quals
			}
			v.Rarg = remaining
			return found, v, quals
		}
	}
	return nil, item, nil
}

func rangeVarNamed(rv *ast.RangeVar, name string) bool {
	if rv.Alias != nil && rv.Alias.Aliasname != nil {
		return *rv.Alias.Aliasname == name
	}
	return rv.Schemaname == nil && rv.Relname != nil && *rv.Relname == name
}

// andQuals conjoins the ON conditions of dissolved inner joins onto a WHERE
// clause; for inner joins the two forms are equivalent.
func andQuals(where ast.Node, quals []ast.Node) ast.Node {
	for _, q := range quals {
		if where == nil {
			where = q
			continue
		}
		where = &ast.BoolExpr{
			Boolop: ast.BoolExprTypeAnd,
			Args:   &ast.List{Items: []ast.Node{where, q}},
		}
	}
	return where
}

func (c *cc) convertCreateTableStatement(n *tsql.CreateTableStatement) ast.Node {
	if n.SchemaObjectName == nil || n.Definition == nil {
		return todo(n)
	}

	stmt := &ast.CreateTableStmt{
		Name: parseTableName(n.SchemaObjectName),
	}

	// Column names in table-level PRIMARY KEY constraints are NOT NULL.
	primaryKey := map[string]bool{}
	for _, constraint := range n.Definition.TableConstraints {
		unique, ok := constraint.(*tsql.UniqueConstraintDefinition)
		if !ok || !unique.IsPrimaryKey {
			continue
		}
		for _, col := range unique.Columns {
			if col.Column == nil || col.Column.MultiPartIdentifier == nil {
				continue
			}
			ids := col.Column.MultiPartIdentifier.Identifiers
			if len(ids) == 0 {
				continue
			}
			primaryKey[identifierValue(ids[len(ids)-1])] = true
		}
	}

	for _, col := range n.Definition.ColumnDefinitions {
		stmt.Cols = append(stmt.Cols, c.convertColumnDefinition(col, primaryKey))
	}

	return stmt
}

func (c *cc) convertColumnDefinition(n *tsql.ColumnDefinition, tablePrimaryKey map[string]bool) *ast.ColumnDef {
	name := identifierValue(n.ColumnIdentifier)
	colDef := &ast.ColumnDef{
		Colname:  name,
		TypeName: dataTypeName(n.DataType),
		Location: c.loc(n),
	}

	// T-SQL columns are nullable unless declared otherwise, except that a
	// rowversion column is NOT NULL unless declared nullable, and sysname
	// is defined as nvarchar(128) NOT NULL.
	if n.Nullable != nil && !n.Nullable.Nullable {
		colDef.IsNotNull = true
	}
	if n.Nullable == nil {
		switch strings.TrimPrefix(colDef.TypeName.Name, "sys.") {
		case "rowversion", "timestamp", "sysname":
			colDef.IsNotNull = true
		}
	}
	// IDENTITY columns are always NOT NULL.
	if n.IdentityOptions != nil {
		colDef.IsNotNull = true
	}
	for _, constraint := range n.Constraints {
		switch cons := constraint.(type) {
		case *tsql.NullableConstraintDefinition:
			colDef.IsNotNull = !cons.Nullable
		case *tsql.UniqueConstraintDefinition:
			if cons.IsPrimaryKey {
				colDef.PrimaryKey = true
				colDef.IsNotNull = true
			}
		}
	}
	if tablePrimaryKey[name] {
		colDef.PrimaryKey = true
		colDef.IsNotNull = true
	}

	return colDef
}

// dataTypeName returns the lowercased base name of a column's declared type,
// e.g. "nvarchar" for NVARCHAR(100). Length and precision arguments do not
// name distinct types.
// dataTypeName is a type as the core reads it: its name, qualified by its
// schema for a user-defined type, with its parameters as type modifiers,
// MAX among them as the word it is.
func dataTypeName(ref tsql.DataTypeReference) *ast.TypeName {
	switch t := ref.(type) {
	case *tsql.SqlDataTypeReference:
		out := &ast.TypeName{Name: identifier(t.SqlDataTypeOption)}
		if t.Name != nil && t.Name.BaseIdentifier != nil {
			out.Name = identifierValue(t.Name.BaseIdentifier)
		}
		for _, p := range t.Parameters {
			switch v := p.(type) {
			case *tsql.IntegerLiteral:
				n, _ := strconv.ParseInt(v.Value, 10, 64)
				out.Typmods = appendTypmod(out.Typmods, &ast.A_Const{Val: &ast.Integer{Ival: n}})
			case *tsql.MaxLiteral:
				out.Typmods = appendTypmod(out.Typmods, &ast.String{Str: "max"})
			}
		}
		return out
	case *tsql.XmlDataTypeReference:
		return &ast.TypeName{Name: "xml"}
	case *tsql.VectorDataTypeReference:
		out := &ast.TypeName{Name: "vector"}
		if t.Dimension != nil {
			n, _ := strconv.ParseInt(t.Dimension.Value, 10, 64)
			out.Typmods = appendTypmod(out.Typmods, &ast.A_Const{Val: &ast.Integer{Ival: n}})
		}
		return out
	case *tsql.UserDataTypeReference:
		if t.Name != nil && t.Name.BaseIdentifier != nil {
			name := identifierValue(t.Name.BaseIdentifier)
			if t.Name.SchemaIdentifier != nil {
				name = identifierValue(t.Name.SchemaIdentifier) + "." + name
			}
			return &ast.TypeName{Name: name}
		}
	}
	return &ast.TypeName{}
}

func appendTypmod(l *ast.List, n ast.Node) *ast.List {
	if l == nil {
		l = &ast.List{}
	}
	l.Items = append(l.Items, n)
	return l
}

func (c *cc) convertDropTableStatement(n *tsql.DropTableStatement) ast.Node {
	stmt := &ast.DropTableStmt{
		IfExists: n.IsIfExists,
	}
	for _, obj := range n.Objects {
		stmt.Tables = append(stmt.Tables, parseTableName(obj))
	}
	return stmt
}

func (c *cc) convertAlterTableAddTableElementStatement(n *tsql.AlterTableAddTableElementStatement) ast.Node {
	if n.SchemaObjectName == nil || n.Definition == nil {
		return todo(n)
	}
	stmt := &ast.AlterTableStmt{
		Table: parseTableName(n.SchemaObjectName),
		Cmds:  &ast.List{},
	}
	for _, col := range n.Definition.ColumnDefinitions {
		def := c.convertColumnDefinition(col, nil)
		stmt.Cmds.Items = append(stmt.Cmds.Items, &ast.AlterTableCmd{
			Name:    &def.Colname,
			Subtype: ast.AT_AddColumn,
			Def:     def,
		})
	}
	return stmt
}

// convertCreateFunctionStatement records a function. A scalar function's
// result SQL Server reports nullable whatever its arguments are. A
// table-valued function returns rows of table(col type, ...), the columns
// it declares; an inline one's are those its query selects, which the
// schema works out from the query, passed as the "query" option.
func (c *cc) convertCreateFunctionStatement(n *tsql.CreateFunctionStatement) ast.Node {
	if n.Name == nil || n.Name.BaseIdentifier == nil {
		return todo(n)
	}
	var returns *ast.TypeName
	var options *ast.List
	switch ret := n.ReturnType.(type) {
	case *tsql.ScalarFunctionReturnType:
		if ret.DataType == nil {
			return todo(n)
		}
		returns = nullableTypeName(dataTypeName(ret.DataType))
	case *tsql.TableValuedFunctionReturnType:
		if ret.DeclareTableVariableBody == nil || ret.DeclareTableVariableBody.Definition == nil {
			return todo(n)
		}
		var cols []string
		for _, col := range ret.DeclareTableVariableBody.Definition.ColumnDefinitions {
			def := c.convertColumnDefinition(col, nil)
			t := def.TypeName
			if !def.IsNotNull {
				t = nullableTypeName(t)
			}
			spelled := core.TypeExprOfTypeName(t)
			if spelled == nil {
				return todo(n)
			}
			cols = append(cols, def.Colname+" "+typeSpelling(t, spelled))
		}
		returns = &ast.TypeName{Spelling: "table(" + strings.Join(cols, ", ") + ")", Setof: true}
	case *tsql.SelectFunctionReturnType:
		if ret.SelectStatement == nil {
			return todo(n)
		}
		returns = &ast.TypeName{Name: "table", Setof: true}
		query := "query"
		options = &ast.List{Items: []ast.Node{&ast.DefElem{Defname: &query, Arg: c.convertSelectStatement(ret.SelectStatement)}}}
	default:
		return todo(n)
	}
	tn := parseTableName(n.Name)
	params := &ast.List{}
	for _, p := range n.Parameters {
		if p.VariableName == nil || p.DataType == nil {
			continue
		}
		name := strings.TrimPrefix(p.VariableName.Value, "@")
		param := &ast.FuncParam{Name: &name, Type: dataTypeName(p.DataType)}
		if p.Value != nil {
			param.DefExpr = c.convertScalarExpression(p.Value)
		}
		params.Items = append(params.Items, param)
	}
	return &ast.CreateFunctionStmt{
		Func:       &ast.FuncName{Schema: tn.Schema, Name: tn.Name},
		Params:     params,
		ReturnType: returns,
		Options:    options,
	}
}

// numericLiteral is a number written with a decimal point, or too large
// for an int, which SQL Server types as the decimal holding its digits:
// 1.50 is a decimal(3,2), 2147483648 a decimal(10,0).
func (c *cc) numericLiteral(value string, n tsql.Node) ast.Node {
	whole, frac, _ := strings.Cut(value, ".")
	whole = strings.TrimLeft(whole, "0")
	scale := int64(len(frac))
	precision := max(int64(len(whole))+scale, 1)
	return &ast.TypeCast{
		Arg: &ast.A_Const{Val: &ast.Float{Str: value}, Location: c.loc(n)},
		TypeName: &ast.TypeName{Name: "decimal", Typmods: appendTypmod(appendTypmod(nil,
			&ast.A_Const{Val: &ast.Integer{Ival: precision}}), &ast.A_Const{Val: &ast.Integer{Ival: scale}})},
		Location: c.loc(n),
	}
}

// typeSpelling spells a type so that it parses back as the same type, which
// for a nullable one is the Nullable(T) it was spelled as.
func typeSpelling(tn *ast.TypeName, t *core.TypeExpr) string {
	if tn.Spelling != "" {
		return tn.Spelling
	}
	return t.String()
}

func (c *cc) convertAlterTableDropTableElementStatement(n *tsql.AlterTableDropTableElementStatement) ast.Node {
	if n.SchemaObjectName == nil {
		return todo(n)
	}
	stmt := &ast.AlterTableStmt{
		Table: parseTableName(n.SchemaObjectName),
		Cmds:  &ast.List{},
	}
	for _, elem := range n.AlterTableDropTableElements {
		if elem.TableElementType != "Column" || elem.Name == nil {
			continue
		}
		name := identifierValue(elem.Name)
		stmt.Cmds.Items = append(stmt.Cmds.Items, &ast.AlterTableCmd{
			Name:      &name,
			Subtype:   ast.AT_DropColumn,
			MissingOk: elem.IsIfExists,
		})
	}
	if len(stmt.Cmds.Items) == 0 {
		return todo(n)
	}
	return stmt
}
