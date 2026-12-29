package dolphin

import (
	"fmt"
	"strings"

	pcast "github.com/sqlc-dev/marino/ast"
	"github.com/sqlc-dev/marino/format"
	"github.com/sqlc-dev/marino/parser"
)

// parenthesize puts exactly one pair of parentheses around every operator
// expression, in place of the ones the author wrote. A redundant pair added or
// dropped by formatting then makes no difference to the fingerprint, and a
// pair that decides what an operator applies to does.
type parenthesize struct{}

func (v parenthesize) Enter(n pcast.Node) (pcast.Node, bool) { return n, false }
func (v parenthesize) Leave(n pcast.Node) (pcast.Node, bool) {
	switch n := n.(type) {
	case *pcast.ParenthesesExpr:
		// Its contents are already wrapped if they need to be.
		return n.Expr, true
	case *pcast.BinaryOperationExpr, *pcast.UnaryOperationExpr,
		*pcast.BetweenExpr, *pcast.PatternInExpr, *pcast.PatternLikeOrIlikeExpr,
		*pcast.PatternRegexpExpr, *pcast.IsNullExpr, *pcast.IsTruthExpr,
		*pcast.SetCollationExpr, *pcast.CompareSubqueryExpr, *pcast.VariableExpr:
		return &pcast.ParenthesesExpr{Expr: n.(pcast.ExprNode)}, true
	case *pcast.FuncCallExpr:
		// The parser renames INSERT() and CHAR(), and the new names don't
		// exist in MySQL. The tree can't tell the two apart.
		switch n.FnName.L {
		case pcast.InsertFunc, pcast.CharFunc:
			return n, false
		}
	}
	return n, true
}

// Fingerprint reduces a statement to a canonical form that survives changes
// in whitespace, keyword case, quoting style and redundant parentheses —
// and nothing else. Identifier case is preserved: MySQL table names are
// case-sensitive on most servers, so a formatting pass that changes one is
// a semantic change and must not fingerprint equal. fmt uses this as its
// proof that a formatted statement still means what the author wrote; a
// statement whose fingerprint it cannot match is left exactly as written.
func (p *Parser) Fingerprint(sql string) (string, error) {
	// A fresh parser: p.pingcap carries per-parse comment state that
	// ParseFile is still using.
	stmts, _, err := parser.New().Parse(sql, "", "")
	if err != nil {
		return "", normalizeErr(err)
	}
	flags := format.RestoreStringSingleQuotes |
		format.RestoreKeyWordUppercase |
		format.RestoreNameBackQuotes
	parts := make([]string, 0, len(stmts))
	for _, s := range stmts {
		n, ok := s.Accept(parenthesize{})
		if !ok {
			return "", fmt.Errorf("fingerprint: rewrite failed")
		}
		var sb strings.Builder
		if err := n.Restore(format.NewRestoreCtx(flags, &sb)); err != nil {
			return "", fmt.Errorf("fingerprint: %w", err)
		}
		parts = append(parts, sb.String())
	}
	return strings.Join(parts, "; "), nil
}
