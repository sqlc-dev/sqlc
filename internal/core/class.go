package core

import (
	"context"
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core/catalogdb"
)

type ClassSpec struct {
	NamespaceOID int64
	Name         string
	// Kind is 'r' for a table and 'v' for a view or a table created from a
	// query.
	Kind string
	// Builtin relations come with the dialect.
	Builtin bool
	Comment string
}

func (c *Catalog) CreateClass(s ClassSpec) (int64, error) {
	oid, err := c.q.CreateClass(context.Background(), catalogdb.CreateClassParams{
		NamespaceOid: s.NamespaceOID,
		Name:         s.Name,
		Kind:         s.Kind,
		Builtin:      boolToInt64(s.Builtin),
		Comment:      s.Comment,
	})
	if err != nil {
		return 0, fmt.Errorf("create class %q: %w", s.Name, err)
	}
	return oid, nil
}

func (c *Catalog) SetClassComment(classOID int64, comment string) error {
	err := c.q.SetClassComment(context.Background(), catalogdb.SetClassCommentParams{
		Oid:     classOID,
		Comment: comment,
	})
	if err != nil {
		return fmt.Errorf("comment on class %d: %w", classOID, err)
	}
	return nil
}

func (c *Catalog) ClassOID(namespaceOID int64, name string) (int64, error) {
	oid, err := c.q.ClassOID(context.Background(), catalogdb.ClassOIDParams{
		NamespaceOid: namespaceOID,
		Name:         name,
	})
	if err != nil {
		return 0, fmt.Errorf("class %q: %w", name, err)
	}
	return oid, nil
}

func (c *Catalog) ClassOIDByName(name string) (int64, error) {
	oid, err := c.q.ClassOIDByName(context.Background(), name)
	if err != nil {
		return 0, fmt.Errorf("class %q: %w", name, err)
	}
	return oid, nil
}

func (c *Catalog) DropClass(classOID int64) error {
	ctx := context.Background()
	if err := c.q.DeleteAttributesByClass(ctx, classOID); err != nil {
		return fmt.Errorf("drop class %d attributes: %w", classOID, err)
	}
	if err := c.q.DeleteClass(ctx, classOID); err != nil {
		return fmt.Errorf("drop class %d: %w", classOID, err)
	}
	return nil
}

func (c *Catalog) RenameClass(classOID int64, name string) error {
	err := c.q.RenameClass(context.Background(), catalogdb.RenameClassParams{
		Oid:     classOID,
		NewName: name,
	})
	if err != nil {
		return fmt.Errorf("rename class %d: %w", classOID, err)
	}
	return nil
}

type ClassInfo struct {
	OID  int64
	Name string
	// Kind is 'r' for a table and 'v' for a view or a table created from a
	// query.
	Kind string
	// Builtin relations come with the dialect.
	Builtin bool
	Comment string
}

// ClassesInNamespace lists a namespace's relations of every kind, tables and
// views alike.
func (c *Catalog) ClassesInNamespace(namespaceOID int64) ([]ClassInfo, error) {
	rows, err := c.q.ListClassesInNamespace(context.Background(), namespaceOID)
	if err != nil {
		return nil, fmt.Errorf("list classes in namespace %d: %w", namespaceOID, err)
	}
	out := make([]ClassInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, ClassInfo{
			OID:     r.Oid,
			Name:    r.Name,
			Kind:    r.Kind,
			Builtin: r.Builtin != 0,
			Comment: r.Comment,
		})
	}
	return out, nil
}
