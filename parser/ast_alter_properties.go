package parser

// AlterTableAddConstraint is ADD CONSTRAINT [IF NOT EXISTS] name CHECK | ASSUME expr.
type AlterTableAddConstraint struct {
	AddPos      Pos
	IfNotExists bool
	Constraint  *ConstraintClause
}

func (a *AlterTableAddConstraint) Pos() Pos {
	return a.AddPos
}

func (a *AlterTableAddConstraint) End() Pos {
	return a.Constraint.End()
}

func (a *AlterTableAddConstraint) AlterType() string {
	return "ADD_CONSTRAINT"
}

func (a *AlterTableAddConstraint) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.Constraint.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableAddConstraint(a)
}

// AlterTableDropConstraint is DROP CONSTRAINT [IF EXISTS] name.
type AlterTableDropConstraint struct {
	DropPos  Pos
	IfExists bool
	Name     *Ident
}

func (a *AlterTableDropConstraint) Pos() Pos {
	return a.DropPos
}

func (a *AlterTableDropConstraint) End() Pos {
	return a.Name.End()
}

func (a *AlterTableDropConstraint) AlterType() string {
	return "DROP_CONSTRAINT"
}

func (a *AlterTableDropConstraint) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.Name.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableDropConstraint(a)
}

// AlterTableModifyComment is MODIFY COMMENT 'comment'.
type AlterTableModifyComment struct {
	ModifyPos Pos
	Comment   *StringLiteral
}

func (a *AlterTableModifyComment) Pos() Pos {
	return a.ModifyPos
}

func (a *AlterTableModifyComment) End() Pos {
	return a.Comment.End()
}

func (a *AlterTableModifyComment) AlterType() string {
	return "MODIFY_COMMENT"
}

func (a *AlterTableModifyComment) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.Comment.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableModifyComment(a)
}

// AlterTableSampleBy is MODIFY SAMPLE BY expr, or REMOVE SAMPLE BY when IsRemove is set and Expr is nil.
type AlterTableSampleBy struct {
	AlterPos     Pos
	StatementEnd Pos
	IsRemove     bool `json:",omitempty"`
	Expr         Expr
}

func (a *AlterTableSampleBy) Pos() Pos {
	return a.AlterPos
}

func (a *AlterTableSampleBy) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableSampleBy) AlterType() string {
	if a.IsRemove {
		return "REMOVE_SAMPLE_BY"
	}
	return "MODIFY_SAMPLE_BY"
}

func (a *AlterTableSampleBy) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if a.Expr != nil {
		if err := a.Expr.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableSampleBy(a)
}

// AlterTableStatistics is one of the actions on column statistics: ADD STATISTICS [IF NOT EXISTS] columns TYPE types,
// MODIFY STATISTICS columns TYPE types, DROP | CLEAR | MATERIALIZE STATISTICS [IF EXISTS] columns. Action is the first
// word, and All is ALL in place of the columns. Types is only for ADD and MODIFY, and Partition (IN PARTITION) only for
// CLEAR and MATERIALIZE.
type AlterTableStatistics struct {
	AlterPos     Pos
	StatementEnd Pos
	Action       string
	IfNotExists  bool `json:",omitempty"`
	IfExists     bool `json:",omitempty"`
	All          bool `json:",omitempty"`
	Columns      []*Ident
	Types        []Expr
	Partition    *PartitionClause
}

func (a *AlterTableStatistics) Pos() Pos {
	return a.AlterPos
}

func (a *AlterTableStatistics) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableStatistics) AlterType() string {
	return a.Action + "_STATISTICS"
}

func (a *AlterTableStatistics) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	for _, column := range a.Columns {
		if err := column.Accept(visitor); err != nil {
			return err
		}
	}
	for _, statisticsType := range a.Types {
		if err := statisticsType.Accept(visitor); err != nil {
			return err
		}
	}
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableStatistics(a)
}
