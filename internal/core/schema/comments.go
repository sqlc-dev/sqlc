package schema

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func applyCommentOnSchema(cat *core.Catalog, stmt *ast.CommentOnSchemaStmt) error {
	if stmt.Schema == nil {
		return fmt.Errorf("comment on schema with nil name")
	}
	oid, err := cat.NamespaceOID(nsName(stmt.Schema.Str))
	if err != nil {
		return err
	}
	return cat.SetNamespaceComment(oid, deref(stmt.Comment))
}

func applyCommentOnClass(cat *core.Catalog, name *ast.TableName, comment *string) error {
	oid, err := lookupClass(cat, name)
	if err != nil {
		return err
	}
	return cat.SetClassComment(oid, deref(comment))
}

func applyCommentOnColumn(cat *core.Catalog, stmt *ast.CommentOnColumnStmt) error {
	if stmt.Col == nil {
		return fmt.Errorf("comment on column with nil name")
	}
	oid, err := lookupClass(cat, stmt.Table)
	if err != nil {
		// PostgreSQL also comments on a composite type's fields this way,
		// which codegen has no use for.
		if stmt.Table != nil {
			tn := &ast.TypeName{Schema: stmt.Table.Schema, Name: stmt.Table.Name}
			if _, typeErr := lookupDeclared(cat, tn); typeErr == nil {
				return nil
			}
		}
		return err
	}
	return cat.SetAttributeComment(oid, stmt.Col.Name, deref(stmt.Comment))
}
