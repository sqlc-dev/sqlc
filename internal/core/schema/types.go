package schema

import (
	"fmt"
	"slices"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

// lookupDeclared finds the type a statement about an existing one names.
func lookupDeclared(cat *core.Catalog, tn *ast.TypeName) (int64, error) {
	if tn == nil {
		return 0, fmt.Errorf("missing type name")
	}
	name := declaredTypeName(tn)
	oid, ok := cat.DeclaredTypeOID(name)
	if !ok {
		return 0, sqlerr.TypeNotFound(name)
	}
	return oid, nil
}

// lookupEnum is lookupDeclared for a statement that only an enum allows, with
// the enum's labels.
func lookupEnum(cat *core.Catalog, tn *ast.TypeName) (int64, []string, error) {
	oid, err := lookupDeclared(cat, tn)
	if err != nil {
		return 0, nil, err
	}
	info, err := cat.LookupType(oid)
	if err != nil {
		return 0, nil, err
	}
	if info.Typtype != "e" {
		return 0, nil, fmt.Errorf("type is not an enum: %s", declaredTypeName(tn))
	}
	labels, err := cat.EnumLabels(oid)
	return oid, labels, err
}

func applyAddEnumValue(cat *core.Catalog, stmt *ast.AlterTypeAddValueStmt) error {
	oid, labels, err := lookupEnum(cat, stmt.Type)
	if err != nil {
		return err
	}
	// The parser reports an empty label, which is a valid one, as none.
	value := deref(stmt.NewValue)
	if slices.Contains(labels, value) {
		if stmt.SkipIfNewValExists {
			return nil
		}
		return fmt.Errorf("enum %s already has value %s", declaredTypeName(stmt.Type), value)
	}
	at := len(labels)
	if stmt.NewValHasNeighbor {
		neighbor := deref(stmt.NewValNeighbor)
		if at = slices.Index(labels, neighbor); at < 0 {
			return fmt.Errorf("enum %s unable to find existing neighbor value %s for new value %s", declaredTypeName(stmt.Type), neighbor, value)
		}
		if stmt.NewValIsAfter {
			at++
		}
	}
	return cat.SetEnumLabels(oid, slices.Insert(labels, at, value))
}

func applyRenameEnumValue(cat *core.Catalog, stmt *ast.AlterTypeRenameValueStmt) error {
	oid, labels, err := lookupEnum(cat, stmt.Type)
	if err != nil {
		return err
	}
	from, to := deref(stmt.OldValue), deref(stmt.NewValue)
	at := slices.Index(labels, from)
	if at < 0 {
		return fmt.Errorf("type %s does not have value %s", declaredTypeName(stmt.Type), from)
	}
	if slices.Contains(labels, to) {
		return fmt.Errorf("type %s already has value %s", declaredTypeName(stmt.Type), to)
	}
	labels[at] = to
	return cat.SetEnumLabels(oid, labels)
}

func applyRenameType(cat *core.Catalog, stmt *ast.RenameTypeStmt) error {
	if stmt.NewName == nil {
		return fmt.Errorf("rename type: empty name")
	}
	oid, err := lookupDeclared(cat, stmt.Type)
	if err != nil {
		return err
	}
	return cat.RenameType(oid, *stmt.NewName)
}

func applyMoveType(cat *core.Catalog, stmt *ast.AlterTypeSetSchemaStmt) error {
	if stmt.NewSchema == nil {
		return fmt.Errorf("alter type: empty schema")
	}
	oid, err := lookupDeclared(cat, stmt.Type)
	if err != nil {
		return err
	}
	nsOID, err := resolveOrCreateNamespace(cat, *stmt.NewSchema)
	if err != nil {
		return err
	}
	return cat.MoveType(oid, nsOID)
}

func applyDropType(cat *core.Catalog, stmt *ast.DropTypeStmt) error {
	for _, tn := range stmt.Types {
		oid, err := lookupDeclared(cat, tn)
		if err != nil {
			if stmt.IfExists {
				continue
			}
			return err
		}
		if err := cat.DropType(oid); err != nil {
			return err
		}
	}
	return nil
}

func applyCommentOnType(cat *core.Catalog, stmt *ast.CommentOnTypeStmt) error {
	oid, err := lookupDeclared(cat, stmt.Type)
	if err != nil {
		return err
	}
	return cat.SetTypeComment(oid, deref(stmt.Comment))
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
