package parser

// AlterTableModifyColumnSetting is MODIFY COLUMN [IF EXISTS] column MODIFY SETTING name = value, ... or, when
// ResetSettings is set instead of Settings, MODIFY COLUMN [IF EXISTS] column RESET SETTING name, ...
type AlterTableModifyColumnSetting struct {
	ModifyPos     Pos
	StatementEnd  Pos
	IfExists      bool
	ColumnName    *NestedIdentifier
	Settings      []*SettingExpr
	ResetSettings []*Ident
}

func (a *AlterTableModifyColumnSetting) Pos() Pos {
	return a.ModifyPos
}

func (a *AlterTableModifyColumnSetting) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableModifyColumnSetting) AlterType() string {
	return "MODIFY_COLUMN_SETTING"
}

func (a *AlterTableModifyColumnSetting) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.ColumnName.Accept(visitor); err != nil {
		return err
	}
	for _, setting := range a.Settings {
		if err := setting.Accept(visitor); err != nil {
			return err
		}
	}
	for _, setting := range a.ResetSettings {
		if err := setting.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableModifyColumnSetting(a)
}

// AlterTableCommentColumn is COMMENT COLUMN [IF EXISTS] column 'comment'.
type AlterTableCommentColumn struct {
	CommentPos Pos
	IfExists   bool
	ColumnName *NestedIdentifier
	Comment    *StringLiteral
}

func (a *AlterTableCommentColumn) Pos() Pos {
	return a.CommentPos
}

func (a *AlterTableCommentColumn) End() Pos {
	return a.Comment.End()
}

func (a *AlterTableCommentColumn) AlterType() string {
	return "COMMENT_COLUMN"
}

func (a *AlterTableCommentColumn) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.ColumnName.Accept(visitor); err != nil {
		return err
	}
	if err := a.Comment.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableCommentColumn(a)
}
