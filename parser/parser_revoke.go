package parser

import "fmt"

// parseGrantTargets parses user, ... | ALL [EXCEPT user, ...], the users a GRANT is to and a REVOKE is from, and
// returns where it ends.
func (p *Parser) parseGrantTargets() (names []*Ident, all bool, except []*Ident, end Pos, err error) {
	if !p.matchKeyword(KeywordAll) {
		if names, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, false, nil, 0, err
		}
		return names, false, nil, names[len(names)-1].End(), nil
	}
	end = p.End()
	_ = p.lexer.consumeToken()
	if p.tryConsumeKeywords(KeywordExcept) {
		if except, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, false, nil, 0, err
		}
		end = except[len(except)-1].End()
	}
	return nil, true, except, end, nil
}

// parseGrantStmt parses a GRANT of privileges, or of roles when it is not one.
func (p *Parser) parseGrantStmt(pos Pos) (Expr, error) {
	state := p.lexer.saveState()
	privileges, err := p.parseGrantPrivilegeStmt(pos)
	if err == nil {
		return privileges, nil
	}
	p.lexer.restoreState(state)
	if roles, roleErr := p.parseGrantRoleStmt(pos); roleErr == nil {
		return roles, nil
	}
	return nil, err
}

func (p *Parser) parseGrantRoleStmt(pos Pos) (*GrantRoleStmt, error) {
	if err := p.expectKeyword(KeywordGrant); err != nil {
		return nil, err
	}
	stmt := &GrantRoleStmt{GrantPos: pos}
	var err error
	if stmt.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
		return nil, err
	}
	if stmt.Roles, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
		return nil, err
	}
	if stmt.OnCluster == nil {
		if stmt.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
			return nil, err
		}
	}
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	if stmt.To, stmt.ToAll, stmt.ToExcept, stmt.StatementEnd, err = p.parseGrantTargets(); err != nil {
		return nil, err
	}
	var optionsEnd Pos
	if stmt.WithOptions, optionsEnd, err = p.parseGrantOptions(p.Pos()); err != nil {
		return nil, err
	}
	if len(stmt.WithOptions) != 0 {
		stmt.StatementEnd = optionsEnd
	}
	return stmt, nil
}

func (p *Parser) parseRevokeStmt(pos Pos) (*RevokeStmt, error) {
	if err := p.expectKeyword(KeywordRevoke); err != nil {
		return nil, err
	}
	stmt := &RevokeStmt{RevokePos: pos}
	var err error
	if stmt.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
		return nil, err
	}
	if p.matchOneOfKeywords(KeywordGrant, KeywordAdmin) {
		stmt.OptionFor = p.current().String
		_ = p.lexer.consumeToken()
		if err := p.expectKeyword(KeywordOption); err != nil {
			return nil, err
		}
		if err := p.expectKeyword(KeywordFor); err != nil {
			return nil, err
		}
	}

	// Privileges are followed by ON source, and roles by FROM.
	state := p.lexer.saveState()
	for {
		privilege, err := p.parsePrivilegeClause(p.Pos())
		if err != nil {
			stmt.Privileges = nil
			break
		}
		stmt.Privileges = append(stmt.Privileges, privilege)
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			break
		}
	}
	if len(stmt.Privileges) > 0 && p.matchKeyword(KeywordOn) {
		_ = p.lexer.consumeToken()
		if stmt.On, err = p.parseGrantSource(p.Pos()); err != nil {
			return nil, err
		}
	} else {
		p.lexer.restoreState(state)
		stmt.Privileges = nil
		if stmt.Roles, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, err
		}
		if stmt.OptionFor == KeywordGrant {
			return nil, fmt.Errorf("GRANT OPTION FOR goes with privileges, not roles")
		}
	}

	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}
	if stmt.From, stmt.FromAll, stmt.FromExcept, stmt.StatementEnd, err = p.parseGrantTargets(); err != nil {
		return nil, err
	}
	return stmt, nil
}
