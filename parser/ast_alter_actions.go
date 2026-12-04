package parser

// AlterTableFetch is FETCH PARTITION partition | PART 'name' FROM 'path', where path is the ZooKeeper path of the
// table to fetch it from.
type AlterTableFetch struct {
	FetchPos     Pos
	StatementEnd Pos
	Partition    *PartitionClause
	Part         *StringLiteral
	From         *StringLiteral
}

func (a *AlterTableFetch) Pos() Pos {
	return a.FetchPos
}

func (a *AlterTableFetch) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableFetch) AlterType() string {
	return "FETCH"
}

func (a *AlterTableFetch) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	if a.Part != nil {
		if err := a.Part.Accept(visitor); err != nil {
			return err
		}
	}
	if err := a.From.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableFetch(a)
}

// AlterTableMove is MOVE PARTITION partition | PART 'name' TO DISK 'disk' | VOLUME 'volume' | TABLE [db.]table.
// TargetKind is DISK, VOLUME or TABLE, and Target is a string literal or, for TABLE, a table identifier. A part cannot
// be moved to a table.
type AlterTableMove struct {
	MovePos      Pos
	StatementEnd Pos
	Partition    *PartitionClause
	Part         *StringLiteral
	TargetKind   string
	Target       Expr
}

func (a *AlterTableMove) Pos() Pos {
	return a.MovePos
}

func (a *AlterTableMove) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableMove) AlterType() string {
	return "MOVE"
}

func (a *AlterTableMove) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	if a.Part != nil {
		if err := a.Part.Accept(visitor); err != nil {
			return err
		}
	}
	if err := a.Target.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableMove(a)
}

// AlterTableForgetPartition is FORGET PARTITION partition.
type AlterTableForgetPartition struct {
	ForgetPos Pos
	Partition *PartitionClause
}

func (a *AlterTableForgetPartition) Pos() Pos {
	return a.ForgetPos
}

func (a *AlterTableForgetPartition) End() Pos {
	return a.Partition.End()
}

func (a *AlterTableForgetPartition) AlterType() string {
	return "FORGET_PARTITION"
}

func (a *AlterTableForgetPartition) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.Partition.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitAlterTableForgetPartition(a)
}

// AlterTableApplyDeletedMask is APPLY DELETED MASK [IN PARTITION partition].
type AlterTableApplyDeletedMask struct {
	ApplyPos     Pos
	StatementEnd Pos
	Partition    *PartitionClause
}

func (a *AlterTableApplyDeletedMask) Pos() Pos {
	return a.ApplyPos
}

func (a *AlterTableApplyDeletedMask) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableApplyDeletedMask) AlterType() string {
	return "APPLY_DELETED_MASK"
}

func (a *AlterTableApplyDeletedMask) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableApplyDeletedMask(a)
}

// AlterTableMaterializeTTL is MATERIALIZE TTL [IN PARTITION partition].
type AlterTableMaterializeTTL struct {
	MaterializedPos Pos
	StatementEnd    Pos
	Partition       *PartitionClause
}

func (a *AlterTableMaterializeTTL) Pos() Pos {
	return a.MaterializedPos
}

func (a *AlterTableMaterializeTTL) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableMaterializeTTL) AlterType() string {
	return "MATERIALIZE_TTL"
}

func (a *AlterTableMaterializeTTL) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableMaterializeTTL(a)
}

// AlterTableMaterializeColumn is MATERIALIZE COLUMN column [IN PARTITION partition].
type AlterTableMaterializeColumn struct {
	MaterializedPos Pos
	StatementEnd    Pos
	ColumnName      *NestedIdentifier
	Partition       *PartitionClause
}

func (a *AlterTableMaterializeColumn) Pos() Pos {
	return a.MaterializedPos
}

func (a *AlterTableMaterializeColumn) End() Pos {
	return a.StatementEnd
}

func (a *AlterTableMaterializeColumn) AlterType() string {
	return "MATERIALIZE_COLUMN"
}

func (a *AlterTableMaterializeColumn) Accept(visitor ASTVisitor) error {
	visitor.Enter(a)
	defer visitor.Leave(a)
	if err := a.ColumnName.Accept(visitor); err != nil {
		return err
	}
	if a.Partition != nil {
		if err := a.Partition.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitAlterTableMaterializeColumn(a)
}
