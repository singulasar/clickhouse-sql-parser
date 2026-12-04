package parser

// BackupStmt is BACKUP elements [ON CLUSTER c] TO destination [SETTINGS ...] [SYNC | ASYNC], or when IsRestore is set
// RESTORE elements [ON CLUSTER c] FROM destination [SETTINGS ...] [SYNC | ASYNC]. The destination is a name, such as
// Null, or a call such as File('path') or Disk('disk', 'path').
type BackupStmt struct {
	BackupPos    Pos
	StatementEnd Pos
	IsRestore    bool
	Elements     []*BackupElement
	OnCluster    *ClusterClause
	Destination  Expr
	Settings     *SettingsClause
	Mode         string // SYNC or ASYNC, empty when left out
}

func (b *BackupStmt) Pos() Pos {
	return b.BackupPos
}

func (b *BackupStmt) End() Pos {
	return b.StatementEnd
}

func (b *BackupStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(b)
	defer visitor.Leave(b)
	for _, element := range b.Elements {
		if err := element.Accept(visitor); err != nil {
			return err
		}
	}
	if b.OnCluster != nil {
		if err := b.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	if err := b.Destination.Accept(visitor); err != nil {
		return err
	}
	if b.Settings != nil {
		if err := b.Settings.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitBackupStmt(b)
}

// BackupElement is one thing to back up or restore: TABLE | TEMPORARY TABLE | VIEW | DICTIONARY | DATABASE name
// [AS new_name] [PARTITIONS p, ...], or ALL, each with its EXCEPT clauses. Kind is those keywords as written, and Name
// is nil for ALL. A database is a TableIdentifier with only Table set.
type BackupElement struct {
	ElementPos Pos
	ElementEnd Pos
	Kind       string
	Name       *TableIdentifier
	NewName    *TableIdentifier
	Partitions []Expr
	Excepts    []*BackupExcept
}

func (b *BackupElement) Pos() Pos {
	return b.ElementPos
}

func (b *BackupElement) End() Pos {
	return b.ElementEnd
}

func (b *BackupElement) Accept(visitor ASTVisitor) error {
	visitor.Enter(b)
	defer visitor.Leave(b)
	if b.Name != nil {
		if err := b.Name.Accept(visitor); err != nil {
			return err
		}
	}
	if b.NewName != nil {
		if err := b.NewName.Accept(visitor); err != nil {
			return err
		}
	}
	for _, partition := range b.Partitions {
		if err := partition.Accept(visitor); err != nil {
			return err
		}
	}
	for _, except := range b.Excepts {
		if err := except.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitBackupElement(b)
}

// BackupExcept is EXCEPT TABLES | DATABASES name, ... Kind is TABLES or DATABASES, whichever of its singular or plural
// spelling was written.
type BackupExcept struct {
	ExceptPos Pos
	ExceptEnd Pos
	Kind      string
	Names     []*TableIdentifier
}

func (b *BackupExcept) Pos() Pos {
	return b.ExceptPos
}

func (b *BackupExcept) End() Pos {
	return b.ExceptEnd
}

func (b *BackupExcept) Accept(visitor ASTVisitor) error {
	visitor.Enter(b)
	defer visitor.Leave(b)
	for _, name := range b.Names {
		if err := name.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitBackupExcept(b)
}
