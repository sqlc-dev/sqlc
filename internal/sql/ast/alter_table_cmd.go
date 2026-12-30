package ast

import "github.com/sqlc-dev/sqlc/internal/sql/format"

const (
	AT_AddColumn AlterTableType = iota
	AT_AlterColumnType
	AT_DropColumn
	AT_DropNotNull
	AT_SetNotNull
	AT_SetComment
	AT_SetColumnComment
	AT_RenameColumn
)

type AlterTableType int

func (t AlterTableType) String() string {
	switch t {
	case AT_AddColumn:
		return "AddColumn"
	case AT_AlterColumnType:
		return "AlterColumnType"
	case AT_DropColumn:
		return "DropColumn"
	case AT_DropNotNull:
		return "DropNotNull"
	case AT_SetNotNull:
		return "SetNotNull"
	case AT_SetComment:
		return "SetComment"
	case AT_SetColumnComment:
		return "SetColumnComment"
	case AT_RenameColumn:
		return "RenameColumn"
	default:
		return "Unknown"
	}
}

type AlterTableCmd struct {
	Tag NodeTag[AlterTableCmd] `json:"tag"`

	Subtype   AlterTableType `json:"subtype"`
	Name      *string        `json:"name,omitempty"`
	Def       *ColumnDef     `json:"def,omitempty"`
	Newowner  *RoleSpec      `json:"newowner,omitempty"`
	Behavior  DropBehavior   `json:"behavior"`
	MissingOk bool           `json:"missing_ok"`
	// Comment is what AT_SetComment says about the table, or
	// AT_SetColumnComment about the column Name.
	Comment *string `json:"comment,omitempty"`
	// NewName is what AT_RenameColumn renames the column Name to. A RENAME
	// COLUMN that is all of its ALTER TABLE is a RenameColumnStmt instead.
	NewName *string `json:"new_name,omitempty"`
}

func (n *AlterTableCmd) Pos() int {
	return 0
}

func (n *AlterTableCmd) Format(buf *TrackedBuffer, d format.Dialect) {
	if n == nil {
		return
	}
	switch n.Subtype {
	case AT_AddColumn:
		buf.WriteString(" ADD COLUMN ")
	case AT_DropColumn:
		buf.WriteString(" DROP COLUMN ")
	}

	buf.astFormat(n.Def, d)
}
