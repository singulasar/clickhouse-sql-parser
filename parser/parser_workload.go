package parser

import (
	"fmt"
	"strings"
)

func (p *Parser) parseCreateWorkload(pos Pos, orReplace bool) (*CreateWorkload, error) {
	if err := p.expectKeyword(KeywordWorkload); err != nil {
		return nil, err
	}
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	if orReplace && ifNotExists {
		return nil, fmt.Errorf("OR REPLACE and IF NOT EXISTS cannot be used together")
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	statementEnd := name.End()

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		statementEnd = onCluster.End()
	}

	var parent *Ident
	if p.tryConsumeKeywords(KeywordIn) {
		if parent, err = p.parseIdent(); err != nil {
			return nil, err
		}
		statementEnd = parent.End()
	}

	var settings []*WorkloadSetting
	if p.tryConsumeKeywords(KeywordSettings) {
		for {
			setting, err := p.parseWorkloadSetting()
			if err != nil {
				return nil, err
			}
			settings = append(settings, setting)
			statementEnd = setting.End()
			if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
				return nil, err
			} else if token == nil {
				break
			}
		}
	}

	return &CreateWorkload{
		CreatePos:    pos,
		StatementEnd: statementEnd,
		OrReplace:    orReplace,
		IfNotExists:  ifNotExists,
		Name:         name,
		OnCluster:    onCluster,
		Parent:       parent,
		Settings:     settings,
	}, nil
}

func (p *Parser) parseWorkloadSetting() (*WorkloadSetting, error) {
	setting, err := p.parseSettingsExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	var resource *Ident
	if p.tryConsumeKeywords(KeywordFor) {
		if resource, err = p.parseIdent(); err != nil {
			return nil, err
		}
	}
	return &WorkloadSetting{Setting: setting, Resource: resource}, nil
}

func (p *Parser) parseCreateResource(pos Pos, orReplace bool) (*CreateResource, error) {
	if err := p.expectKeyword(KeywordResource); err != nil {
		return nil, err
	}
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	if orReplace && ifNotExists {
		return nil, fmt.Errorf("OR REPLACE and IF NOT EXISTS cannot be used together")
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}
	var operations []*ResourceOperation
	for {
		operation, err := p.parseResourceOperation()
		if err != nil {
			return nil, err
		}
		operations = append(operations, operation)
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			break
		}
	}
	statementEnd := p.End()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return &CreateResource{
		CreatePos:    pos,
		StatementEnd: statementEnd,
		OrReplace:    orReplace,
		IfNotExists:  ifNotExists,
		Name:         name,
		OnCluster:    onCluster,
		Operations:   operations,
	}, nil
}

func (p *Parser) parseResourceOperation() (*ResourceOperation, error) {
	operation := &ResourceOperation{OperationPos: p.Pos()}
	switch {
	case p.matchOneOfKeywords(KeywordRead, KeywordWrite):
		operation.Kind = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
		if p.tryConsumeKeywords(KeywordAny) {
			operation.Kind += " " + KeywordAny
			operation.OperationEnd = p.End()
			if err := p.expectKeyword(KeywordDisk); err != nil {
				return nil, err
			}
			operation.Kind += " " + KeywordDisk
			return operation, nil
		}
		operation.OperationEnd = p.End()
		if err := p.expectKeyword(KeywordDisk); err != nil {
			return nil, err
		}
		operation.Kind += " " + KeywordDisk
		disk, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		operation.Disk = disk
		operation.OperationEnd = disk.End()
	case p.matchOneOfKeywords(KeywordMaster, KeywordWorker):
		operation.Kind = strings.ToUpper(p.current().String) + " " + KeywordThread
		_ = p.lexer.consumeToken()
		operation.OperationEnd = p.End()
		if err := p.expectKeyword(KeywordThread); err != nil {
			return nil, err
		}
	case p.matchKeyword(KeywordMemory):
		operation.Kind = KeywordMemory + " " + KeywordReservation
		_ = p.lexer.consumeToken()
		operation.OperationEnd = p.End()
		if err := p.expectKeyword(KeywordReservation); err != nil {
			return nil, err
		}
	case p.matchKeyword(KeywordQuery):
		operation.Kind = KeywordQuery
		operation.OperationEnd = p.End()
		_ = p.lexer.consumeToken()
	default:
		return nil, fmt.Errorf("expected READ, WRITE, MASTER, WORKER, MEMORY or QUERY, got %s", p.currentTokenKind())
	}
	return operation, nil
}
