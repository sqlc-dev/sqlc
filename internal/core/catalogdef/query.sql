-- Queries against sqlc's own sql_* catalog tables, compiled by sqlc's
-- SQLite engine. Regenerate with `go generate ./internal/core/...`.

-- ============================ sql_namespace ============================

-- name: CreateNamespace :execlastid
INSERT INTO sql_namespace (name) VALUES (?);

-- name: NamespaceOID :one
SELECT oid FROM sql_namespace WHERE name = ?;

-- name: NamespaceOIDFold :one
-- The namespace a folded name refers to, preferring the one spelled that way.
SELECT oid FROM sql_namespace
WHERE name = sqlc.arg(name) COLLATE NOCASE
ORDER BY name = sqlc.arg(name) DESC, oid
LIMIT 1;

-- name: ListNamespaces :many
SELECT oid, name, comment FROM sql_namespace ORDER BY oid;

-- name: SetNamespaceComment :exec
UPDATE sql_namespace SET comment = ? WHERE oid = ?;

-- ============================== sql_dialect ============================

-- name: CreateDialect :execlastid
INSERT INTO sql_dialect (name) VALUES (?);

-- name: DialectOID :one
SELECT oid FROM sql_dialect WHERE name = ?;

-- name: SeededDialect :one
-- The dialect a catalog was seeded with. A catalog is built for exactly one,
-- so a restored catalog finds it without being told its name.
SELECT oid, name FROM sql_dialect ORDER BY oid LIMIT 1;

-- name: SetDialectFlag :exec
INSERT INTO sql_dialect_flag (dialect_oid, key, value)
VALUES (?, ?, ?)
ON CONFLICT(dialect_oid, key) DO UPDATE SET value = excluded.value;

-- name: DialectFlag :one
SELECT value FROM sql_dialect_flag WHERE dialect_oid = ? AND key = ?;

-- =============================== sql_type ==============================

-- name: CreateType :execlastid
INSERT INTO sql_type
    (name, expr, typtype, category, preferred, namespace_oid, dialect_oid,
     family_oid, element_oid, base_oid, canonical_oid, not_null)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateTypeArg :exec
INSERT INTO sql_type_arg
    (type_oid, ord, label, arg_type_oid, nullable, int_value, bool_value, string_value, ident)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: TypeArgs :many
SELECT ord, label, arg_type_oid, nullable, int_value, bool_value, string_value, ident
FROM sql_type_arg
WHERE type_oid = ?
ORDER BY ord;

-- name: TypeOIDByExpr :one
SELECT t.oid
FROM sql_type t
JOIN sql_namespace ns ON ns.oid = t.namespace_oid
WHERE t.expr = sqlc.arg(expr)
ORDER BY
    CASE ns.name
        WHEN 'pg_catalog' THEN 0
        WHEN 'public' THEN 1
        ELSE 2
    END,
    ns.name
LIMIT 1;

-- name: TypeOIDsByNameInNamespaces :many
SELECT oid, namespace_oid FROM sql_type
WHERE name = sqlc.arg(name) AND family_oid IS NULL
  AND namespace_oid IN (sqlc.slice(namespace_oids));

-- name: TypeOIDByNameInNamespace :one
SELECT oid FROM sql_type
WHERE namespace_oid = ? AND name = ? AND family_oid IS NULL;

-- name: TypeOIDByExprInNamespace :one
SELECT oid FROM sql_type WHERE namespace_oid = ? AND expr = ?;

-- name: TypeOIDByName :one
-- The family spelled name: an instance carries its family's name too, and
-- is found by its expression instead.
SELECT t.oid
FROM sql_type t
JOIN sql_namespace ns ON ns.oid = t.namespace_oid
WHERE t.name = sqlc.arg(name) AND t.family_oid IS NULL
ORDER BY
    CASE ns.name
        WHEN 'pg_catalog' THEN 0
        WHEN 'public' THEN 1
        ELSE 2
    END,
    ns.name
LIMIT 1;

-- name: TypeNameByOID :one
SELECT name FROM sql_type WHERE oid = ?;

-- name: TypeOIDsInCategory :many
-- The families of a category: an instance inherits its family's category
-- and an alias stands for the row it points at, so neither is listed.
SELECT oid FROM sql_type
WHERE dialect_oid = ? AND category = ?
  AND family_oid IS NULL AND canonical_oid IS NULL
ORDER BY oid;

-- name: LookupType :one
SELECT oid, namespace_oid, name, expr, category, typtype, preferred,
       family_oid, element_oid, base_oid, canonical_oid, not_null
FROM sql_type
WHERE oid = ?;

-- name: DeclaredTypes :many
-- The enums and composite types a schema declared, in the order it did.
SELECT oid, name, typtype, comment
FROM sql_type
WHERE namespace_oid = ? AND family_oid IS NULL AND typtype IN ('e', 'c')
ORDER BY oid;

-- name: EnumFamilies :many
SELECT name FROM sql_type
WHERE family_oid IS NULL AND typtype = 'f'
ORDER BY oid;

-- name: UpdateType :exec
UPDATE sql_type
SET namespace_oid = ?, name = ?, expr = ?, typtype = ?, category = ?,
    element_oid = ?, base_oid = ?, not_null = ?
WHERE oid = ?;

-- name: SetTypeExpr :exec
UPDATE sql_type SET expr = ? WHERE oid = ?;

-- name: SetTypeComment :exec
UPDATE sql_type SET comment = ? WHERE oid = ?;

-- name: TypeInstancesUsing :many
-- The instances that take a type as an argument, as an array of it does.
SELECT DISTINCT t.oid
FROM sql_type t
JOIN sql_type_arg a ON a.type_oid = t.oid
WHERE a.arg_type_oid = ? AND t.family_oid IS NOT NULL
ORDER BY t.oid;

-- name: DeleteTypeArgs :exec
DELETE FROM sql_type_arg WHERE type_oid = ?;

-- name: DeleteTypeArgsOfType :exec
DELETE FROM sql_type_arg WHERE arg_type_oid = ?;

-- name: TablesUsingType :many
SELECT DISTINCT c.oid
FROM sql_class c
JOIN sql_attribute a ON a.class_oid = c.oid
WHERE a.type_oid = ? AND c.kind = 'r'
ORDER BY c.oid;

-- name: DeleteAttributesOfType :exec
DELETE FROM sql_attribute WHERE type_oid = ?;

-- name: DeleteOperatorsOfType :exec
DELETE FROM sql_operator
WHERE left_type_oid = sqlc.arg(type_oid)
   OR right_type_oid = sqlc.arg(type_oid)
   OR result_type_oid = sqlc.arg(type_oid);

-- name: DeleteProcsOfType :exec
DELETE FROM sql_proc
WHERE return_type_oid = sqlc.arg(type_oid)
   OR oid IN (SELECT a.proc_oid FROM sql_proc_arg a WHERE a.type_oid = sqlc.arg(type_oid));

-- name: DeleteOrphanedProcArgs :exec
DELETE FROM sql_proc_arg
WHERE proc_oid NOT IN (SELECT oid FROM sql_proc);

-- name: DeleteType :exec
DELETE FROM sql_type WHERE oid = ?;

-- name: CreateTypeRewrite :exec
INSERT INTO sql_type_rewrite (dialect_oid, ord, pattern, template, cond)
VALUES (?, ?, ?, ?, ?);

-- name: ListTypeRewrites :many
SELECT pattern, template, cond FROM sql_type_rewrite
WHERE dialect_oid = ? ORDER BY ord;

-- name: CreateTypeAffinity :exec
INSERT INTO sql_type_affinity (dialect_oid, ord, words, type_oid)
VALUES (?, ?, ?, ?);

-- name: ListTypeAffinities :many
SELECT words, type_oid FROM sql_type_affinity
WHERE dialect_oid = ? ORDER BY ord;

-- =============================== sql_class =============================

-- name: CreateClass :execlastid
INSERT INTO sql_class (namespace_oid, name, kind, builtin, comment)
VALUES (?, ?, ?, ?, ?);

-- name: SetClassComment :exec
UPDATE sql_class SET comment = ? WHERE oid = ?;

-- name: ClassOID :one
SELECT oid FROM sql_class WHERE namespace_oid = ? AND name = ?;

-- name: ClassOIDByName :one
SELECT oid FROM sql_class WHERE name = ? LIMIT 1;

-- name: ListClassesInNamespace :many
SELECT oid, name, kind, builtin, comment FROM sql_class
WHERE namespace_oid = ?
ORDER BY oid;

-- name: DeleteClass :exec
DELETE FROM sql_class WHERE oid = ?;

-- name: RenameClass :exec
UPDATE sql_class SET name = sqlc.arg(new_name) WHERE oid = sqlc.arg(oid);

-- ============================= sql_attribute ===========================

-- name: CreateAttribute :exec
INSERT INTO sql_attribute (
    class_oid, name, type_oid, not_null, has_default, num,
    decl_type, auto_increment, is_primary_key, is_unique, hidden, source_oid,
    comment
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SetAttributePrimaryKey :exec
UPDATE sql_attribute SET is_primary_key = 1, not_null = 1
WHERE class_oid = ? AND name = ?;

-- name: SetAttributeUnique :exec
UPDATE sql_attribute SET is_unique = 1
WHERE class_oid = ? AND name = ?;

-- name: DeleteAttributesByClass :exec
DELETE FROM sql_attribute WHERE class_oid = ?;

-- name: DeleteAttribute :exec
DELETE FROM sql_attribute WHERE class_oid = ? AND name = ?;

-- name: RenameAttribute :exec
UPDATE sql_attribute SET name = sqlc.arg(new_name)
WHERE class_oid = sqlc.arg(class_oid) AND name = sqlc.arg(name);

-- name: SetAttributeType :exec
UPDATE sql_attribute SET type_oid = sqlc.arg(type_oid), decl_type = sqlc.arg(decl_type)
WHERE class_oid = sqlc.arg(class_oid) AND name = sqlc.arg(name);

-- name: SetAttributeNotNull :exec
UPDATE sql_attribute SET not_null = sqlc.arg(not_null)
WHERE class_oid = sqlc.arg(class_oid) AND name = sqlc.arg(name);

-- name: SetAttributeComment :execrows
UPDATE sql_attribute SET comment = sqlc.arg(comment)
WHERE class_oid = sqlc.arg(class_oid) AND name = sqlc.arg(name);

-- name: MaxAttributeNum :one
SELECT CAST(COALESCE(MAX(num), 0) AS INTEGER) AS num FROM sql_attribute WHERE class_oid = ?;

-- name: ResolveColumn :one
SELECT a.oid, a.class_oid, a.name, t.name AS type_name, a.type_oid, a.not_null,
       a.decl_type, a.auto_increment, a.is_primary_key, a.is_unique
FROM sql_attribute a
JOIN sql_class c ON c.oid = a.class_oid
JOIN sql_type t ON t.oid = a.type_oid
WHERE c.name = sqlc.arg(table_name) AND a.name = sqlc.arg(column_name);

-- name: TableColumns :many
SELECT a.oid, a.class_oid, a.name, t.name AS type_name, a.type_oid, a.not_null,
       a.decl_type, a.auto_increment, a.is_primary_key, a.is_unique
FROM sql_attribute a
JOIN sql_class c ON c.oid = a.class_oid
JOIN sql_type t ON t.oid = a.type_oid
WHERE c.name = ?
ORDER BY a.num;

-- name: ClassAttributes :many
SELECT oid, name, type_oid, not_null, hidden, source_oid
FROM sql_attribute
WHERE class_oid = ?
ORDER BY num;

-- name: ListClassColumns :many
SELECT a.name AS column_name, a.type_oid, a.not_null, a.comment
FROM sql_attribute a
JOIN sql_type t ON t.oid = a.type_oid
WHERE a.class_oid = ? AND a.hidden = 0
ORDER BY a.num;

-- name: LookupAttribute :one
SELECT ns.name AS schema_name, cls.name AS table_name, a.name AS column_name, a.num,
       a.decl_type, a.auto_increment, a.is_primary_key, a.is_unique, a.not_null,
       a.source_oid
FROM sql_attribute a
JOIN sql_class cls ON cls.oid = a.class_oid
JOIN sql_namespace ns ON ns.oid = cls.namespace_oid
WHERE a.oid = ?;

-- ============================ sql_constraint ===========================

-- name: CreateConstraint :exec
INSERT INTO sql_constraint (class_oid, name, kind, columns) VALUES (?, ?, ?, ?);

-- =============================== sql_proc ==============================

-- name: CreateProc :execlastid
INSERT INTO sql_proc
    (namespace_oid, dialect_oid, name, kind,
     return_type_oid, return_set, return_nullable, return_template, strict, variadic_kind,
     output_for)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListOutputFunctions :many
SELECT name, output_for FROM sql_proc
WHERE output_for <> ''
ORDER BY oid;

-- name: CreateProcArg :exec
INSERT INTO sql_proc_arg (proc_oid, ord, name, type_oid, mode, has_default)
VALUES (?, ?, ?, ?, ?, ?);

-- name: ProcArgTypes :many
SELECT type_oid FROM sql_proc_arg
WHERE proc_oid = ? AND mode IN ('i', 'b', 'v')
ORDER BY ord;

-- name: FindProcsAnyNamespace :many
SELECT oid, name, kind, return_type_oid, return_nullable, return_template
FROM sql_proc
WHERE name = ? AND kind <> 'p';

-- name: FindProcsInNamespaces :many
SELECT oid, name, kind, return_type_oid, return_nullable, return_template
FROM sql_proc
WHERE name = sqlc.arg(name) AND kind <> 'p'
  AND namespace_oid IN (sqlc.slice(namespace_oids));

-- name: FindProcedures :many
SELECT oid, name, namespace_oid FROM sql_proc
WHERE name = ? AND kind = 'p'
ORDER BY oid DESC;

-- name: ProcArgs :many
SELECT name, type_oid, mode, has_default FROM sql_proc_arg
WHERE proc_oid = ?
ORDER BY ord;

-- ============================= sql_operator ============================

-- name: CreateOperator :execlastid
INSERT INTO sql_operator
    (namespace_oid, dialect_oid, name,
     left_type_oid, right_type_oid, result_type_oid, proc_oid)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: FindOperators :many
SELECT oid, name, left_type_oid, right_type_oid, result_type_oid, proc_oid
FROM sql_operator
WHERE name = sqlc.arg(name)
  AND (sqlc.arg(left_type_oid) = 0 OR left_type_oid = sqlc.arg(left_type_oid))
  AND (sqlc.arg(right_type_oid) = 0 OR right_type_oid = sqlc.arg(right_type_oid));

-- =============================== sql_cast ==============================

-- name: CreateCast :exec
INSERT INTO sql_cast (source_type_oid, target_type_oid, proc_oid, context, dialect_oid)
VALUES (?, ?, ?, ?, ?);

-- name: FindCast :one
SELECT source_type_oid, target_type_oid, proc_oid, context, dialect_oid
FROM sql_cast
WHERE source_type_oid = ? AND target_type_oid = ?;
