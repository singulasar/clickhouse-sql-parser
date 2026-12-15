package parser

// GrantRoleStmt is GRANT [ON CLUSTER c] role, ... TO user, ... [WITH ADMIN OPTION] [WITH REPLACE OPTION].
type GrantRoleStmt struct {
	GrantPos     Pos
	StatementEnd Pos
	OnCluster    *ClusterClause
	Roles        []*Ident
	To           []*Ident

	WithAdminOption   bool `json:",omitempty"`
	WithReplaceOption bool `json:",omitempty"`
}

func (g *GrantRoleStmt) Pos() Pos {
	return g.GrantPos
}

func (g *GrantRoleStmt) End() Pos {
	return g.StatementEnd
}

func (g *GrantRoleStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(g)
	defer visitor.Leave(g)
	if g.OnCluster != nil {
		if err := g.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	for _, names := range [][]*Ident{g.Roles, g.To} {
		for _, name := range names {
			if err := name.Accept(visitor); err != nil {
				return err
			}
		}
	}
	return visitor.VisitGrantRoleStmt(g)
}

type RevokeOptionFor string

const (
	RevokeOptionForNone  RevokeOptionFor = ""
	RevokeOptionForGrant RevokeOptionFor = "GRANT"
	RevokeOptionForAdmin RevokeOptionFor = "ADMIN"
)

// RevokeStmt is REVOKE [ON CLUSTER c] [GRANT OPTION FOR | ADMIN OPTION FOR] privilege, ... ON source FROM user, ...,
// or REVOKE [ON CLUSTER c] [ADMIN OPTION FOR] role, ... FROM user, .... It has Privileges and On for the first and
// Roles for the second. OptionFor is GRANT or ADMIN, and empty when there is no OPTION FOR. From is nil when FromAll
// is set.
type RevokeStmt struct {
	RevokePos    Pos
	StatementEnd Pos
	OnCluster    *ClusterClause
	OptionFor    RevokeOptionFor
	Privileges   []*PrivilegeClause
	On           *TableIdentifier
	Roles        []*Ident
	From         []*Ident
	FromAll      bool     `json:",omitempty"`
	FromExcept   []*Ident `json:",omitempty"`
}

func (r *RevokeStmt) Pos() Pos {
	return r.RevokePos
}

func (r *RevokeStmt) End() Pos {
	return r.StatementEnd
}

func (r *RevokeStmt) Accept(visitor ASTVisitor) error {
	visitor.Enter(r)
	defer visitor.Leave(r)
	if r.OnCluster != nil {
		if err := r.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	for _, privilege := range r.Privileges {
		if err := privilege.Accept(visitor); err != nil {
			return err
		}
	}
	if r.On != nil {
		if err := r.On.Accept(visitor); err != nil {
			return err
		}
	}
	for _, names := range [][]*Ident{r.Roles, r.From, r.FromExcept} {
		for _, name := range names {
			if err := name.Accept(visitor); err != nil {
				return err
			}
		}
	}
	return visitor.VisitRevokeStmt(r)
}
