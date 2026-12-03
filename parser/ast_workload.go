package parser

// CreateWorkload is CREATE [OR REPLACE] WORKLOAD [IF NOT EXISTS] name [ON CLUSTER c] [IN parent] [SETTINGS name = value [FOR resource], ...].
type CreateWorkload struct {
	CreatePos    Pos
	StatementEnd Pos
	OrReplace    bool
	IfNotExists  bool
	Name         *Ident
	OnCluster    *ClusterClause
	Parent       *Ident
	Settings     []*WorkloadSetting
}

func (c *CreateWorkload) Pos() Pos {
	return c.CreatePos
}

func (c *CreateWorkload) End() Pos {
	return c.StatementEnd
}

func (c *CreateWorkload) Type() string {
	return "WORKLOAD"
}

func (c *CreateWorkload) Accept(visitor ASTVisitor) error {
	visitor.Enter(c)
	defer visitor.Leave(c)
	if err := c.Name.Accept(visitor); err != nil {
		return err
	}
	if c.OnCluster != nil {
		if err := c.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	if c.Parent != nil {
		if err := c.Parent.Accept(visitor); err != nil {
			return err
		}
	}
	for _, setting := range c.Settings {
		if err := setting.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitCreateWorkload(c)
}

// WorkloadSetting is a `name = value` setting of a workload, optionally limited to one resource with FOR resource.
type WorkloadSetting struct {
	Setting  *SettingExpr
	Resource *Ident
}

func (w *WorkloadSetting) Pos() Pos {
	return w.Setting.Pos()
}

func (w *WorkloadSetting) End() Pos {
	if w.Resource != nil {
		return w.Resource.End()
	}
	return w.Setting.End()
}

func (w *WorkloadSetting) Accept(visitor ASTVisitor) error {
	visitor.Enter(w)
	defer visitor.Leave(w)
	if err := w.Setting.Accept(visitor); err != nil {
		return err
	}
	if w.Resource != nil {
		if err := w.Resource.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitWorkloadSetting(w)
}

// CreateResource is CREATE [OR REPLACE] RESOURCE [IF NOT EXISTS] name [ON CLUSTER c] (operation, ...).
type CreateResource struct {
	CreatePos    Pos
	StatementEnd Pos
	OrReplace    bool
	IfNotExists  bool
	Name         *Ident
	OnCluster    *ClusterClause
	Operations   []*ResourceOperation
}

func (c *CreateResource) Pos() Pos {
	return c.CreatePos
}

func (c *CreateResource) End() Pos {
	return c.StatementEnd
}

func (c *CreateResource) Type() string {
	return "RESOURCE"
}

func (c *CreateResource) Accept(visitor ASTVisitor) error {
	visitor.Enter(c)
	defer visitor.Leave(c)
	if err := c.Name.Accept(visitor); err != nil {
		return err
	}
	if c.OnCluster != nil {
		if err := c.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	for _, operation := range c.Operations {
		if err := operation.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitCreateResource(c)
}

// ResourceOperation is one operation of a resource. Kind is WRITE DISK, READ DISK, WRITE ANY DISK, READ ANY DISK,
// MASTER THREAD, WORKER THREAD, QUERY or MEMORY RESERVATION, and Disk is set only for WRITE DISK and READ DISK.
type ResourceOperation struct {
	OperationPos Pos
	OperationEnd Pos
	Kind         string
	Disk         *Ident
}

func (r *ResourceOperation) Pos() Pos {
	return r.OperationPos
}

func (r *ResourceOperation) End() Pos {
	return r.OperationEnd
}

func (r *ResourceOperation) Accept(visitor ASTVisitor) error {
	visitor.Enter(r)
	defer visitor.Leave(r)
	if r.Disk != nil {
		if err := r.Disk.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitResourceOperation(r)
}
