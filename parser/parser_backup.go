package parser

import (
	"fmt"
	"strings"
)

func (p *Parser) parseBackupStmt(pos Pos) (*BackupStmt, error) {
	stmt := &BackupStmt{BackupPos: pos, IsRestore: p.matchKeyword(KeywordRestore)}
	if !stmt.IsRestore {
		if err := p.expectKeyword(KeywordBackup); err != nil {
			return nil, err
		}
	} else {
		_ = p.lexer.consumeToken()
	}

	for {
		element, err := p.parseBackupElement()
		if err != nil {
			return nil, err
		}
		stmt.Elements = append(stmt.Elements, element)
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			break
		}
	}

	var err error
	if stmt.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
		return nil, err
	}

	direction := KeywordTo
	if stmt.IsRestore {
		direction = KeywordFrom
	}
	if err := p.expectKeyword(direction); err != nil {
		return nil, err
	}
	if stmt.Destination, err = p.parseBackupDestination(); err != nil {
		return nil, err
	}
	stmt.StatementEnd = stmt.Destination.End()

	// SETTINGS and SYNC | ASYNC follow in either order.
	for {
		switch {
		case stmt.Settings == nil && p.matchKeyword(KeywordSettings):
			if stmt.Settings, err = p.tryParseSettingsClause(p.Pos()); err != nil {
				return nil, err
			}
			stmt.StatementEnd = stmt.Settings.End()
		case stmt.Mode == BackupModeNone && p.matchOneOfKeywords(KeywordSync, KeywordAsync):
			stmt.Mode = BackupMode(strings.ToUpper(p.current().String))
			stmt.StatementEnd = p.End()
			_ = p.lexer.consumeToken()
		default:
			return stmt, nil
		}
	}
}

func (p *Parser) parseBackupDestination() (Expr, error) {
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if !p.matchTokenKind(TokenKindLParen) {
		return name, nil
	}
	args, err := p.parseTableArgList(p.Pos())
	if err != nil {
		return nil, err
	}
	return &TableFunctionExpr{Name: name, Args: args}, nil
}

func (p *Parser) parseBackupElement() (*BackupElement, error) {
	element := &BackupElement{ElementPos: p.Pos()}
	var err error
	switch {
	case p.matchKeyword(KeywordAll):
		element.Kind = BackupKindAll
		element.ElementEnd = p.End()
		_ = p.lexer.consumeToken()
	case p.tryConsumeKeywords(KeywordTemporary):
		if err = p.expectKeyword(KeywordTable); err != nil {
			return nil, err
		}
		element.Kind = BackupKindTable
		element.Temporary = true
	case p.matchOneOfKeywords(KeywordTable, KeywordView, KeywordDictionary, KeywordDatabase):
		element.Kind = BackupKind(strings.ToUpper(p.current().String))
		_ = p.lexer.consumeToken()
	default:
		return nil, fmt.Errorf("expected TABLE, TEMPORARY TABLE, VIEW, DICTIONARY, DATABASE or ALL, got %q", p.currentTokenString())
	}

	switch element.Kind {
	case BackupKindDatabase:
		if element.Database, err = p.parseIdent(); err != nil {
			return nil, err
		}
		element.ElementEnd = element.Database.End()
		if p.tryConsumeKeywords(KeywordAs) {
			if element.NewDatabase, err = p.parseIdent(); err != nil {
				return nil, err
			}
			element.ElementEnd = element.NewDatabase.End()
		}
	case BackupKindAll:
	case BackupKindTable, BackupKindView, BackupKindDictionary:
		if element.Name, err = p.parseBackupTable(element.Temporary); err != nil {
			return nil, err
		}
		element.ElementEnd = element.Name.End()
		if p.tryConsumeKeywords(KeywordAs) {
			if element.NewName, err = p.parseBackupTable(element.Temporary); err != nil {
				return nil, err
			}
			element.ElementEnd = element.NewName.End()
		}
		if p.matchOneOfKeywords(KeywordPartition, KeywordPartitions) {
			_ = p.lexer.consumeToken()
			for {
				partition, err := p.parseExpr(p.Pos())
				if err != nil {
					return nil, err
				}
				element.Partitions = append(element.Partitions, partition)
				element.ElementEnd = partition.End()
				if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
					return nil, err
				} else if token == nil {
					break
				}
			}
		}
	}

	if element.Excepts, err = p.parseBackupExcepts(element.Kind); err != nil {
		return nil, err
	}
	if last := len(element.Excepts) - 1; last >= 0 {
		element.ElementEnd = element.Excepts[last].End()
	}
	return element, nil
}

// parseBackupExcepts parses the EXCEPT clauses of an element. A database can leave out tables, and ALL can leave out
// databases and then tables, each at most once. A table, view or dictionary cannot leave anything out.
func (p *Parser) parseBackupExcepts(kind BackupKind) ([]*BackupExcept, error) {
	var allowed []BackupExceptKind
	switch kind {
	case BackupKindDatabase:
		allowed = []BackupExceptKind{BackupExceptTables}
	case BackupKindAll:
		allowed = []BackupExceptKind{BackupExceptDatabases, BackupExceptTables}
	case BackupKindTable, BackupKindView, BackupKindDictionary:
	}
	var excepts []*BackupExcept
	for p.matchKeyword(KeywordExcept) {
		except, err := p.parseBackupExcept()
		if err != nil {
			return nil, err
		}
		for len(allowed) > 0 && allowed[0] != except.Kind {
			allowed = allowed[1:]
		}
		if len(allowed) == 0 {
			return nil, fmt.Errorf("EXCEPT %s is not allowed here", except.Kind)
		}
		allowed = allowed[1:]
		excepts = append(excepts, except)
	}
	return excepts, nil
}

// parseBackupTable parses a table name, which is qualified with a database unless the table is temporary.
func (p *Parser) parseBackupTable(temporary bool) (*TableIdentifier, error) {
	if !temporary {
		return p.parseTableIdentifier(p.Pos())
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &TableIdentifier{Table: name}, nil
}

// parseBackupExcept parses EXCEPT TABLES | DATABASES names. The tables are qualified and the databases are not.
func (p *Parser) parseBackupExcept() (*BackupExcept, error) {
	except := &BackupExcept{ExceptPos: p.Pos()}
	if err := p.expectKeyword(KeywordExcept); err != nil {
		return nil, err
	}
	switch {
	case p.matchOneOfKeywords(KeywordTable, KeywordTables):
		except.Kind = BackupExceptTables
	case p.matchOneOfKeywords(KeywordDatabase, KeywordDatabases):
		except.Kind = BackupExceptDatabases
	default:
		return nil, fmt.Errorf("expected TABLES or DATABASES after EXCEPT, got %q", p.currentTokenString())
	}
	_ = p.lexer.consumeToken()

	for {
		if except.Kind == BackupExceptTables {
			name, err := p.parseTableIdentifier(p.Pos())
			if err != nil {
				return nil, err
			}
			except.Tables = append(except.Tables, name)
			except.ExceptEnd = name.End()
		} else {
			name, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			except.Databases = append(except.Databases, name)
			except.ExceptEnd = name.End()
		}
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			return except, nil
		}
	}
}
