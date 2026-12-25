package core

import (
	"context"
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core/catalogdb"
)

func (c *Catalog) CreateNamespace(name string) (int64, error) {
	oid, err := c.q.CreateNamespace(context.Background(), name)
	if err != nil {
		return 0, fmt.Errorf("create namespace %q: %w", name, err)
	}
	return oid, nil
}

func (c *Catalog) NamespaceOID(name string) (int64, error) {
	oid, err := c.q.NamespaceOID(context.Background(), name)
	if err != nil {
		return 0, fmt.Errorf("namespace %q: %w", name, err)
	}
	return oid, nil
}

type NamespaceInfo struct {
	OID     int64
	Name    string
	Comment string
}

func (c *Catalog) Namespaces() ([]NamespaceInfo, error) {
	rows, err := c.q.ListNamespaces(context.Background())
	if err != nil {
		return nil, fmt.Errorf("list namespaces: %w", err)
	}
	out := make([]NamespaceInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, NamespaceInfo{OID: r.Oid, Name: r.Name, Comment: r.Comment})
	}
	return out, nil
}

func (c *Catalog) SetNamespaceComment(oid int64, comment string) error {
	err := c.q.SetNamespaceComment(context.Background(), catalogdb.SetNamespaceCommentParams{
		Oid:     oid,
		Comment: comment,
	})
	if err != nil {
		return fmt.Errorf("comment on namespace %d: %w", oid, err)
	}
	return nil
}
