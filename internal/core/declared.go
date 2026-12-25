package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core/catalogdb"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

// typtypeUndeclared marks a type name a schema has used that neither the
// dialect nor, so far, the schema has declared.
const typtypeUndeclared = "u"

// TyptypeEnumFamily marks a type of the dialect's that a column lists its
// values in, as MySQL's enum('a', 'b').
const TyptypeEnumFamily = "f"

// DeclaredType is an enum or a composite type a schema declared.
type DeclaredType struct {
	Name    string
	Comment string
	// IsEnum tells an enum from a composite type, and Labels are its values.
	IsEnum bool
	Labels []string
}

// DeclaredTypes lists the enums and composite types a schema declared in a
// namespace, in the order it did.
func (c *Catalog) DeclaredTypes(namespaceOID int64) ([]DeclaredType, error) {
	rows, err := c.q.DeclaredTypes(context.Background(), namespaceOID)
	if err != nil {
		return nil, fmt.Errorf("declared types in namespace %d: %w", namespaceOID, err)
	}
	out := make([]DeclaredType, 0, len(rows))
	for _, r := range rows {
		t := DeclaredType{Name: r.Name, Comment: r.Comment, IsEnum: r.Typtype == "e"}
		if t.IsEnum {
			if t.Labels, err = c.EnumLabels(r.Oid); err != nil {
				return nil, err
			}
		}
		out = append(out, t)
	}
	return out, nil
}

// EnumFamilies names the dialect's types that a column lists its values in,
// such as MySQL's enum and set.
func (c *Catalog) EnumFamilies() ([]string, error) {
	names, err := c.q.EnumFamilies(context.Background())
	if err != nil {
		return nil, fmt.Errorf("enum families: %w", err)
	}
	return names, nil
}

// declaredType finds the row of a type a schema may have declared.
func (c *Catalog) declaredType(name string) (TypeInfo, bool) {
	oid, err := c.familyOIDByQualifiedName(strings.ToLower(name))
	if err != nil {
		return TypeInfo{}, false
	}
	info, err := c.LookupType(oid)
	return info, err == nil
}

// DeclaredTypeOID is the type a statement such as ALTER TYPE or DROP TYPE
// refers to, which has to be one the schema declared.
func (c *Catalog) DeclaredTypeOID(name string) (int64, bool) {
	info, ok := c.declaredType(name)
	if !ok {
		return 0, false
	}
	switch info.Typtype {
	case "e", "c", "d", "r":
		return info.OID, true
	}
	return 0, false
}

// EnumLabels lists an enum's values in order.
func (c *Catalog) EnumLabels(oid int64) ([]string, error) {
	rows, err := c.q.TypeArgs(context.Background(), oid)
	if err != nil {
		return nil, fmt.Errorf("type oid %d: labels: %w", oid, err)
	}
	labels := make([]string, 0, len(rows))
	for _, r := range rows {
		labels = append(labels, r.StringValue.String)
	}
	return labels, nil
}

// SetEnumLabels replaces an enum's values.
func (c *Catalog) SetEnumLabels(oid int64, labels []string) error {
	if err := c.q.DeleteTypeArgs(context.Background(), oid); err != nil {
		return fmt.Errorf("type oid %d: labels: %w", oid, err)
	}
	args := make([]TypeArg, len(labels))
	for i := range labels {
		args[i].String = &labels[i]
	}
	return c.insertTypeArgs(oid, "enum", args, nil)
}

// CompositeField is the type of a composite type's field. A domain over a
// composite type has the fields of the type it stands on.
func (c *Catalog) CompositeField(oid int64, field string) (*TypeExpr, bool) {
	for _, oid := range c.ResolutionChain(oid) {
		info, err := c.LookupType(oid)
		if err != nil || info.Typtype != "c" {
			continue
		}
		rows, err := c.q.TypeArgs(context.Background(), oid)
		if err != nil {
			return nil, false
		}
		for _, r := range rows {
			if r.Label != field || !r.ArgTypeOid.Valid {
				continue
			}
			t, err := c.TypeExprOf(r.ArgTypeOid.Int64)
			return t, err == nil
		}
	}
	return nil, false
}

// SetTypeComment records what COMMENT ON TYPE says about a type.
func (c *Catalog) SetTypeComment(oid int64, comment string) error {
	err := c.q.SetTypeComment(context.Background(), catalogdb.SetTypeCommentParams{
		Oid:     oid,
		Comment: comment,
	})
	if err != nil {
		return fmt.Errorf("comment on type oid %d: %w", oid, err)
	}
	return nil
}

// RenameType renames a declared type. Whatever has the type keeps it.
func (c *Catalog) RenameType(oid int64, name string) error {
	info, err := c.LookupType(oid)
	if err != nil {
		return err
	}
	info.Name = name
	return c.relocateType(info)
}

// MoveType moves a declared type to another namespace.
func (c *Catalog) MoveType(oid, namespaceOID int64) error {
	info, err := c.LookupType(oid)
	if err != nil {
		return err
	}
	info.NamespaceOID = namespaceOID
	return c.relocateType(info)
}

// relocateType writes a type's new name or namespace, unless another type has
// it, and respells the instances whose expressions the type is part of.
func (c *Catalog) relocateType(info TypeInfo) error {
	existing, err := c.q.TypeOIDByNameInNamespace(context.Background(), catalogdb.TypeOIDByNameInNamespaceParams{
		NamespaceOid: info.NamespaceOID,
		Name:         info.Name,
	})
	if err == nil && existing != info.OID {
		return sqlerr.TypeExists(info.Name)
	}
	if err := c.updateType(info); err != nil {
		return err
	}
	return c.respellInstances(info.OID)
}

// respellInstances rewrites the canonical spelling of every instance that
// takes the type as an argument, however deep: an array of mood is found by
// the name mood has.
func (c *Catalog) respellInstances(oid int64) error {
	ctx := context.Background()
	instances, err := c.q.TypeInstancesUsing(ctx, nullInt64(oid))
	if err != nil {
		return fmt.Errorf("instances of type oid %d: %w", oid, err)
	}
	for _, instance := range instances {
		expr, err := c.TypeExprOf(instance)
		if err != nil {
			return err
		}
		if err := c.q.SetTypeExpr(ctx, catalogdb.SetTypeExprParams{Expr: expr.Key(), Oid: instance}); err != nil {
			return fmt.Errorf("type %q: %w", expr.Key(), err)
		}
		if err := c.respellInstances(instance); err != nil {
			return err
		}
	}
	c.types.resetTypes()
	return nil
}

// updateType writes a changed family row.
func (c *Catalog) updateType(t TypeInfo) error {
	err := c.q.UpdateType(context.Background(), catalogdb.UpdateTypeParams{
		NamespaceOid: t.NamespaceOID,
		Name:         t.Name,
		Expr:         strings.ToLower(t.Name),
		Typtype:      t.Typtype,
		Category:     nullString(t.Category),
		ElementOid:   nullInt64(t.ElementOID),
		BaseOid:      nullInt64(t.BaseOID),
		NotNull:      boolToInt64(t.NotNull),
		Oid:          t.OID,
	})
	if err != nil {
		return fmt.Errorf("type %q: %w", t.Name, err)
	}
	c.types.resetTypes()
	return nil
}

// DropType removes a type along with what depends on it, which is the columns,
// fields and functions that have it. PostgreSQL refuses to drop a type that
// something depends on unless the statement says CASCADE, so a schema that
// drops one that is in use has asked for this. DuckDB is the same, except that
// it drops the whole table a column is in.
func (c *Catalog) DropType(oid int64) error {
	ctx := context.Background()
	arg := nullInt64(oid)
	instances, err := c.q.TypeInstancesUsing(ctx, arg)
	if err != nil {
		return fmt.Errorf("instances of type oid %d: %w", oid, err)
	}
	for _, instance := range instances {
		if err := c.DropType(instance); err != nil {
			return err
		}
	}
	if flag, _ := c.DialectFlag(c.dialectOID, FlagDropTypeCascade); flag == "table" {
		tables, err := c.q.TablesUsingType(ctx, oid)
		if err != nil {
			return fmt.Errorf("tables using type oid %d: %w", oid, err)
		}
		for _, table := range tables {
			if err := c.DropClass(table); err != nil {
				return err
			}
		}
	}
	for _, del := range []func() error{
		func() error { return c.q.DeleteAttributesOfType(ctx, oid) },
		func() error { return c.q.DeleteOperatorsOfType(ctx, arg) },
		func() error { return c.q.DeleteProcsOfType(ctx, oid) },
		func() error { return c.q.DeleteOrphanedProcArgs(ctx) },
		func() error { return c.q.DeleteTypeArgsOfType(ctx, arg) },
		func() error { return c.q.DeleteTypeArgs(ctx, oid) },
		func() error { return c.q.DeleteType(ctx, oid) },
	} {
		if err := del(); err != nil {
			return fmt.Errorf("drop type oid %d: %w", oid, err)
		}
	}
	c.types.resetTypes()
	return nil
}
