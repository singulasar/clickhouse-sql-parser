package parser

// SetRoleStmt is SET ROLE DEFAULT | NONE | ALL [EXCEPT role, ...] | role, ... [EXCEPT role, ...]. Mode is DEFAULT, NONE or
// ALL, and empty when roles are named.
type SetRoleStmt struct {
	SetPos       Pos
	StatementEnd Pos
	Mode         string
	Roles        []*Ident
	Except       []*Ident `json:",omitempty"`
}

func (s *SetRoleStmt) Pos() Pos {
	return s.SetPos
}

func (s *SetRoleStmt) End() Pos {
	return s.StatementEnd
}

func (s *SetRoleStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(s)
	defer visitor.Leave(s)
	for _, names := range [][]*Ident{s.Roles, s.Except} {
		for _, name := range names {
			if err := name.Accept(visitor); err != nil {
				return err
			}
		}
	}
	return visitor.VisitSetRoleStmt(s)
}

// SetDefaultRoleStmt is SET DEFAULT ROLE [ON CLUSTER c] NONE | ALL | role, ... [EXCEPT role, ...] TO user, ... | ALL
// [EXCEPT user, ...]. Mode is NONE or ALL, and empty when roles are named.
type SetDefaultRoleStmt struct {
	SetPos       Pos
	StatementEnd Pos
	OnCluster    *ClusterClause
	Mode         string
	Roles        []*Ident
	Except       []*Ident `json:",omitempty"`
	To           []*Ident
	ToAll        bool     `json:",omitempty"`
	ToExcept     []*Ident `json:",omitempty"`
}

func (s *SetDefaultRoleStmt) Pos() Pos {
	return s.SetPos
}

func (s *SetDefaultRoleStmt) End() Pos {
	return s.StatementEnd
}

func (s *SetDefaultRoleStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(s)
	defer visitor.Leave(s)
	if s.OnCluster != nil {
		if err := s.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	for _, names := range [][]*Ident{s.Roles, s.Except, s.To, s.ToExcept} {
		for _, name := range names {
			if err := name.Accept(visitor); err != nil {
				return err
			}
		}
	}
	return visitor.VisitSetDefaultRoleStmt(s)
}

// ExecuteAsStmt is EXECUTE AS user [statement], where user is a name or a string. Statement is nil when the user is
// the whole statement.
type ExecuteAsStmt struct {
	ExecutePos Pos
	User       Expr
	Statement  Expr
}

func (e *ExecuteAsStmt) Pos() Pos {
	return e.ExecutePos
}

func (e *ExecuteAsStmt) End() Pos {
	if e.Statement != nil {
		return e.Statement.End()
	}
	return e.User.End()
}

func (e *ExecuteAsStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(e)
	defer visitor.Leave(e)
	if err := e.User.Accept(visitor); err != nil {
		return err
	}
	if e.Statement != nil {
		if err := e.Statement.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitExecuteAsStmt(e)
}

// MoveAccessStmt is MOVE USER | ROLE | QUOTA | [SETTINGS] PROFILE name, ... TO storage, where storage is a name or a
// string. Kind is USER, ROLE, QUOTA or SETTINGS PROFILE.
type MoveAccessStmt struct {
	MovePos Pos
	Kind    string
	Names   []*Ident
	Storage Expr
}

func (m *MoveAccessStmt) Pos() Pos {
	return m.MovePos
}

func (m *MoveAccessStmt) End() Pos {
	return m.Storage.End()
}

func (m *MoveAccessStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(m)
	defer visitor.Leave(m)
	for _, name := range m.Names {
		if err := name.Accept(visitor); err != nil {
			return err
		}
	}
	if err := m.Storage.Accept(visitor); err != nil {
		return err
	}
	return visitor.VisitMoveAccessStmt(m)
}
