package parser

type BackupMode string

const (
	BackupModeNone  BackupMode = ""
	BackupModeSync  BackupMode = "SYNC"
	BackupModeAsync BackupMode = "ASYNC"
)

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
	Mode         BackupMode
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

type BackupKind string

const (
	BackupKindAll        BackupKind = "ALL"
	BackupKindTable      BackupKind = "TABLE"
	BackupKindView       BackupKind = "VIEW"
	BackupKindDictionary BackupKind = "DICTIONARY"
	BackupKindDatabase   BackupKind = "DATABASE"
)

// BackupElement is one thing to back up or restore: [TEMPORARY] TABLE | VIEW | DICTIONARY | DATABASE name
// [AS new_name] [PARTITIONS p, ...], or ALL, each with its EXCEPT clauses. A database is in Database and NewDatabase
// and the others are in Name and NewName. All four are nil for ALL, which has no name.
type BackupElement struct {
	ElementPos  Pos
	ElementEnd  Pos
	Kind        BackupKind
	Temporary   bool `json:",omitempty"`
	Name        *TableIdentifier
	NewName     *TableIdentifier
	Database    *Ident
	NewDatabase *Ident
	Partitions  []Expr
	Excepts     []*BackupExcept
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
	if b.Database != nil {
		if err := b.Database.Accept(visitor); err != nil {
			return err
		}
	}
	if b.NewDatabase != nil {
		if err := b.NewDatabase.Accept(visitor); err != nil {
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

type BackupExceptKind string

const (
	BackupExceptTables    BackupExceptKind = "TABLES"
	BackupExceptDatabases BackupExceptKind = "DATABASES"
)

// BackupExcept is EXCEPT TABLES | DATABASES name, ... Kind is TABLES or DATABASES, whichever of its singular or plural
// spelling was written. The names are in Tables or in Databases, according to Kind.
type BackupExcept struct {
	ExceptPos Pos
	ExceptEnd Pos
	Kind      BackupExceptKind
	Tables    []*TableIdentifier `json:",omitempty"`
	Databases []*Ident           `json:",omitempty"`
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
	for _, name := range b.Tables {
		if err := name.Accept(visitor); err != nil {
			return err
		}
	}
	for _, name := range b.Databases {
		if err := name.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitBackupExcept(b)
}
