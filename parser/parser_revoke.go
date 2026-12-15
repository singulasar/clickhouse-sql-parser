package parser

import (
	"fmt"
	"strings"
)

// parseRevokeTargets parses the users a REVOKE is from: user, ... | ALL, and then an optional EXCEPT user, ... It
// returns where it ends.
func (p *Parser) parseRevokeTargets() (names []*Ident, all bool, except []*Ident, end Pos, err error) {
	if p.matchKeyword(KeywordAll) {
		all = true
		end = p.End()
		_ = p.lexer.consumeToken()
	} else {
		if names, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, false, nil, 0, err
		}
		end = names[len(names)-1].End()
	}
	if p.tryConsumeKeywords(KeywordExcept) {
		if except, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, false, nil, 0, err
		}
		end = except[len(except)-1].End()
	}
	return names, all, except, end, nil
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
	if err := p.tryParseGrantCluster(&stmt.OnCluster, &stmt.StatementEnd); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	if stmt.To, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
		return nil, err
	}
	stmt.StatementEnd = stmt.To[len(stmt.To)-1].End()
	// WITH ADMIN OPTION and WITH REPLACE OPTION, in that order and at most once each.
	allowed := []string{KeywordAdmin, KeywordReplace}
	for p.tryConsumeKeywords(KeywordWith) {
		option, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
		name := strings.ToUpper(option.Name)
		for len(allowed) > 0 && allowed[0] != name {
			allowed = allowed[1:]
		}
		if len(allowed) == 0 {
			return nil, fmt.Errorf("WITH %s OPTION is not allowed here", option.Name)
		}
		allowed = allowed[1:]
		stmt.StatementEnd = p.End()
		if err := p.expectKeyword(KeywordOption); err != nil {
			return nil, err
		}
		if name == KeywordAdmin {
			stmt.WithAdminOption = true
		} else {
			stmt.WithReplaceOption = true
		}
	}
	if err := p.tryParseGrantCluster(&stmt.OnCluster, &stmt.StatementEnd); err != nil {
		return nil, err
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
	// GRANT OPTION FOR and ADMIN OPTION FOR; a role can be called grant or admin, so OPTION tells them apart.
	if p.matchOneOfKeywords(KeywordGrant, KeywordAdmin) {
		state := p.lexer.saveState()
		optionFor := RevokeOptionFor(strings.ToUpper(p.current().String))
		_ = p.lexer.consumeToken()
		if !p.tryConsumeKeywords(KeywordOption) {
			p.lexer.restoreState(state)
		} else {
			if err := p.expectKeyword(KeywordFor); err != nil {
				return nil, err
			}
			stmt.OptionFor = optionFor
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
		if stmt.OptionFor == RevokeOptionForAdmin {
			return nil, fmt.Errorf("ADMIN OPTION FOR goes with roles, not privileges")
		}
	} else {
		p.lexer.restoreState(state)
		stmt.Privileges = nil
		if stmt.Roles, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return nil, err
		}
		if stmt.OptionFor == RevokeOptionForGrant {
			return nil, fmt.Errorf("GRANT OPTION FOR goes with privileges, not roles")
		}
	}
	if err := p.tryParseGrantCluster(&stmt.OnCluster, &stmt.StatementEnd); err != nil {
		return nil, err
	}

	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}
	if stmt.From, stmt.FromAll, stmt.FromExcept, stmt.StatementEnd, err = p.parseRevokeTargets(); err != nil {
		return nil, err
	}
	if err := p.tryParseGrantCluster(&stmt.OnCluster, &stmt.StatementEnd); err != nil {
		return nil, err
	}
	return stmt, nil
}

// tryParseGrantCluster parses ON CLUSTER, if there is none yet. GRANT and REVOKE take it after the keyword, after what
// is granted or revoked, or at the end, and it moves the end of the statement along.
func (p *Parser) tryParseGrantCluster(cluster **ClusterClause, end *Pos) error {
	if *cluster != nil {
		return nil
	}
	parsed, err := p.tryParseClusterClause(p.Pos())
	if err != nil || parsed == nil {
		return err
	}
	*cluster = parsed
	*end = parsed.End()
	return nil
}
