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
		case stmt.Mode == "" && p.matchOneOfKeywords(KeywordSync, KeywordAsync):
			stmt.Mode = strings.ToUpper(p.current().String)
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
		element.Kind = KeywordAll
		element.ElementEnd = p.End()
		_ = p.lexer.consumeToken()
	case p.tryConsumeKeywords(KeywordTemporary):
		if err = p.expectKeyword(KeywordTable); err != nil {
			return nil, err
		}
		element.Kind = KeywordTemporary + " " + KeywordTable
	case p.matchOneOfKeywords(KeywordTable, KeywordView, KeywordDictionary, KeywordDatabase):
		element.Kind = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
	default:
		return nil, fmt.Errorf("expected TABLE, TEMPORARY TABLE, VIEW, DICTIONARY, DATABASE or ALL, got %q", p.currentTokenString())
	}

	if element.Kind != KeywordAll {
		if element.Name, err = p.parseBackupName(element.Kind != KeywordDatabase); err != nil {
			return nil, err
		}
		element.ElementEnd = element.Name.End()
		if p.tryConsumeKeywords(KeywordAs) {
			if element.NewName, err = p.parseBackupName(element.Kind != KeywordDatabase); err != nil {
				return nil, err
			}
			element.ElementEnd = element.NewName.End()
		}
		if element.Kind != KeywordDatabase && p.matchOneOfKeywords(KeywordPartition, KeywordPartitions) {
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

	// A database can leave out tables, and ALL can leave out databases and then tables, each at most once.
	// A table, view or dictionary cannot leave anything out.
	var allowed []string
	switch element.Kind {
	case KeywordDatabase:
		allowed = []string{KeywordTables}
	case KeywordAll:
		allowed = []string{KeywordDatabases, KeywordTables}
	}
	for p.matchKeyword(KeywordExcept) {
		except, err := p.parseBackupExcept(element.Kind == KeywordAll)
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
		element.Excepts = append(element.Excepts, except)
		element.ElementEnd = except.End()
	}
	return element, nil
}

// parseBackupName parses a name, which is qualified with a database unless it is the name of a database or of something
// that is left out of one.
func (p *Parser) parseBackupName(qualified bool) (*TableIdentifier, error) {
	if qualified {
		return p.parseTableIdentifier(p.Pos())
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &TableIdentifier{Table: name}, nil
}

// parseBackupExcept parses EXCEPT TABLES | DATABASES names. The tables left out of ALL are qualified, and the other names are not.
func (p *Parser) parseBackupExcept(qualifyTables bool) (*BackupExcept, error) {
	except := &BackupExcept{ExceptPos: p.Pos()}
	if err := p.expectKeyword(KeywordExcept); err != nil {
		return nil, err
	}
	switch {
	case p.matchOneOfKeywords(KeywordTable, KeywordTables):
		except.Kind = KeywordTables
	case p.matchOneOfKeywords(KeywordDatabase, KeywordDatabases):
		except.Kind = KeywordDatabases
	default:
		return nil, fmt.Errorf("expected TABLES or DATABASES after EXCEPT, got %q", p.currentTokenString())
	}
	_ = p.lexer.consumeToken()

	for {
		name, err := p.parseBackupName(qualifyTables && except.Kind == KeywordTables)
		if err != nil {
			return nil, err
		}
		except.Names = append(except.Names, name)
		except.ExceptEnd = name.End()
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			return except, nil
		}
	}
}
