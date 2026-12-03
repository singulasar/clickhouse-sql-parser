package parser

// CreateIndex is CREATE [UNIQUE] INDEX [IF NOT EXISTS] name ON table [ON CLUSTER c] columns [TYPE type] [GRANULARITY n].
// ColumnType and Granularity are nil when TYPE and GRANULARITY are left out.
type CreateIndex struct {
	CreatePos    Pos
	StatementEnd Pos
	IsUnique     bool
	IfNotExists  bool
	Name         *Ident
	Table        *TableIdentifier
	OnCluster    *ClusterClause
	ColumnExpr   *ColumnExpr
	ColumnType   Expr
	Granularity  *NumberLiteral
}

func (c *CreateIndex) Pos() Pos {
	return c.CreatePos
}

func (c *CreateIndex) End() Pos {
	return c.StatementEnd
}

func (c *CreateIndex) Type() string {
	return "INDEX"
}

func (c *CreateIndex) Accept(visitor ASTVisitor) error {
	visitor.Enter(c)
	defer visitor.Leave(c)
	if err := c.Name.Accept(visitor); err != nil {
		return err
	}
	if err := c.Table.Accept(visitor); err != nil {
		return err
	}
	if c.OnCluster != nil {
		if err := c.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	if err := c.ColumnExpr.Accept(visitor); err != nil {
		return err
	}
	if c.ColumnType != nil {
		if err := c.ColumnType.Accept(visitor); err != nil {
			return err
		}
	}
	if c.Granularity != nil {
		if err := c.Granularity.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitCreateIndex(c)
}

// DropIndex is DROP INDEX [IF EXISTS] name ON table [ON CLUSTER c].
type DropIndex struct {
	DropPos      Pos
	StatementEnd Pos
	IfExists     bool
	Name         *Ident
	Table        *TableIdentifier
	OnCluster    *ClusterClause
}

func (d *DropIndex) Pos() Pos {
	return d.DropPos
}

func (d *DropIndex) End() Pos {
	return d.StatementEnd
}

func (d *DropIndex) Type() string {
	return "DROP INDEX"
}

func (d *DropIndex) Accept(visitor ASTVisitor) error {
	visitor.Enter(d)
	defer visitor.Leave(d)
	if err := d.Name.Accept(visitor); err != nil {
		return err
	}
	if err := d.Table.Accept(visitor); err != nil {
		return err
	}
	if d.OnCluster != nil {
		if err := d.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitDropIndex(d)
}
