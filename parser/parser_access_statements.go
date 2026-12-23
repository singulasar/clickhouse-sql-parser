package parser

import (
	"fmt"
	"strings"
)

// parseSetOrRoleStmt parses SET, which is SET ROLE or SET DEFAULT ROLE unless it sets settings. ROLE followed by = is
// the setting of that name.
func (p *Parser) parseSetOrRoleStmt(pos Pos) (Expr, error) {
	state := p.lexer.saveState()
	_ = p.lexer.consumeToken() // SET
	switch {
	case p.tryConsumeKeywords(KeywordDefault, KeywordRole):
		return p.parseSetDefaultRole(pos)
	case p.tryConsumeKeywords(KeywordRole):
		if !p.matchTokenKind(TokenKindSingleEQ) {
			return p.parseSetRole(pos)
		}
	}
	p.lexer.restoreState(state)
	return p.parseSetStmt(pos)
}

// parseRoleSelection parses NONE | ALL | role, ... and an EXCEPT role, ... after it, and with allowDefault also DEFAULT.
func (p *Parser) parseRoleSelection(allowDefault bool) (mode string, roles, except []*Ident, end Pos, err error) {
	switch {
	case p.matchKeyword(KeywordNone), p.matchKeyword(KeywordAll), allowDefault && p.matchKeyword(KeywordDefault):
		mode = strings.ToUpper(p.current().String)
		end = p.End()
		_ = p.lexer.consumeToken()
		if mode == KeywordDefault {
			return mode, nil, nil, end, nil
		}
	default:
		if roles, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return "", nil, nil, 0, err
		}
		end = roles[len(roles)-1].End()
	}
	if p.tryConsumeKeywords(KeywordExcept) {
		if except, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
			return "", nil, nil, 0, err
		}
		end = except[len(except)-1].End()
	}
	return mode, roles, except, end, nil
}

func (p *Parser) parseSetRole(pos Pos) (*SetRoleStmt, error) {
	stmt := &SetRoleStmt{SetPos: pos}
	var err error
	stmt.Mode, stmt.Roles, stmt.Except, stmt.StatementEnd, err = p.parseRoleSelection(true)
	if err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *Parser) parseSetDefaultRole(pos Pos) (*SetDefaultRoleStmt, error) {
	stmt := &SetDefaultRoleStmt{SetPos: pos}
	var err error
	if stmt.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
		return nil, err
	}
	if stmt.Mode, stmt.Roles, stmt.Except, _, err = p.parseRoleSelection(false); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	if stmt.To, stmt.ToAll, stmt.ToExcept, stmt.StatementEnd, err = p.parseRevokeTargets(); err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *Parser) parseExecuteAsStmt(pos Pos) (*ExecuteAsStmt, error) {
	if err := p.expectKeyword(KeywordExecute); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordAs); err != nil {
		return nil, err
	}
	stmt := &ExecuteAsStmt{ExecutePos: pos}
	var err error
	if p.matchTokenKind(TokenKindString) {
		stmt.User, err = p.parseString(p.Pos())
	} else {
		stmt.User, err = p.parseIdent()
	}
	if err != nil {
		return nil, err
	}
	if p.current() != nil && !p.matchTokenKind(";") && !p.matchKeyword(KeywordFormat) {
		if stmt.Statement, err = p.parseStmt(p.Pos()); err != nil {
			return nil, err
		}
	}
	return stmt, nil
}

func (p *Parser) parseMoveAccessStmt(pos Pos) (*MoveAccessStmt, error) {
	if err := p.expectKeyword(KeywordMove); err != nil {
		return nil, err
	}
	stmt := &MoveAccessStmt{MovePos: pos}
	switch {
	case p.tryConsumeKeywords(KeywordSettings, KeywordProfile), p.tryConsumeKeywords(KeywordProfile):
		stmt.Kind = KeywordSettings + " " + KeywordProfile
	case p.matchOneOfKeywords(KeywordUser, KeywordRole, KeywordQuota):
		stmt.Kind = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
	default:
		return nil, fmt.Errorf("expected USER, ROLE, QUOTA or PROFILE after MOVE, got %q", p.currentTokenString())
	}
	var err error
	if stmt.Names, err = p.parsePrivilegeRoles(p.Pos()); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	if p.matchTokenKind(TokenKindString) {
		stmt.Storage, err = p.parseString(p.Pos())
	} else {
		stmt.Storage, err = p.parseIdent()
	}
	if err != nil {
		return nil, err
	}
	return stmt, nil
}
