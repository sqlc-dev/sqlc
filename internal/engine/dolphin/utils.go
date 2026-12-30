package dolphin

import (
	pcast "github.com/sqlc-dev/marino/ast"
	"github.com/sqlc-dev/marino/mysql"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (c *cc) parseTableName(n *pcast.TableName) *ast.TableName {
	return &ast.TableName{
		Schema: c.identifier(n.Schema.String()),
		Name:   c.identifier(n.Name.String()),
	}
}

func (c *cc) toList(node pcast.Node) *ast.List {
	var items []ast.Node
	switch n := node.(type) {
	case *pcast.TableName:
		if schema := n.Schema.String(); schema != "" {
			items = append(items, c.NewIdentifier(schema))
		}
		items = append(items, c.NewIdentifier(n.Name.String()))
	default:
		return nil
	}
	return &ast.List{Items: items}
}

func isNotNull(n *pcast.ColumnDef) bool {
	for i := range n.Options {
		if n.Options[i].Tp == pcast.ColumnOptionNotNull {
			return true
		}
		if n.Options[i].Tp == pcast.ColumnOptionPrimaryKey {
			return true
		}
	}
	return false
}

// convertToRangeVarList flattens the table references of an UPDATE or DELETE
// into the tables and subqueries they join. A table function such as
// JSON_TABLE, which sqlc has no node for, is left out: a query can read its
// columns but never write to them.
func convertToRangeVarList(list *ast.List, result *ast.List) {
	if len(list.Items) == 0 {
		return
	}
	switch rel := list.Items[0].(type) {

	// Special case for joins in updates
	case *ast.JoinExpr:
		for _, arg := range []ast.Node{rel.Larg, rel.Rarg} {
			if nested, ok := arg.(*ast.List); ok {
				convertToRangeVarList(nested, result)
			} else {
				convertToRangeVarList(&ast.List{Items: []ast.Node{arg}}, result)
			}
		}

	case *ast.RangeVar, *ast.RangeSubselect:
		result.Items = append(result.Items, rel)
	}
}

func isUnsigned(n *pcast.ColumnDef) bool {
	return mysql.HasUnsignedFlag(n.Tp.GetFlag())
}
