package parser

// parseConstraintBody parses name CHECK | ASSUME expr, which follows CONSTRAINT.
func (p *Parser) parseConstraintBody(constraintPos Pos) (*ConstraintClause, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	kind := ConstraintKindCheck
	if p.tryConsumeKeywords(KeywordAssume) {
		kind = ConstraintKindAssume
	} else if err := p.expectKeyword(KeywordCheck); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &ConstraintClause{
		ConstraintPos: constraintPos,
		Constraint:    ident,
		Expr:          expr,
		Kind:          kind,
	}, nil
}

func (p *Parser) parseAlterTableAddConstraint(pos Pos) (AlterTableClause, error) {
	constraintPos := p.Pos()
	if err := p.expectKeyword(KeywordConstraint); err != nil {
		return nil, err
	}
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	constraint, err := p.parseConstraintBody(constraintPos)
	if err != nil {
		return nil, err
	}
	return &AlterTableAddConstraint{AddPos: pos, IfNotExists: ifNotExists, Constraint: constraint}, nil
}

func (p *Parser) parseAlterTableDropConstraint(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordConstraint); err != nil {
		return nil, err
	}
	ifExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &AlterTableDropConstraint{DropPos: pos, IfExists: ifExists, Name: name}, nil
}

func (p *Parser) parseAlterTableModifyComment(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordComment); err != nil {
		return nil, err
	}
	comment, err := p.parseString(p.Pos())
	if err != nil {
		return nil, err
	}
	return &AlterTableModifyComment{ModifyPos: pos, Comment: comment}, nil
}

// parseAlterTableSampleBy parses SAMPLE BY, which follows MODIFY with an expression or REMOVE without one.
func (p *Parser) parseAlterTableSampleBy(pos Pos, isRemove bool) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordSample); err != nil {
		return nil, err
	}
	statementEnd := p.End()
	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}
	alter := &AlterTableSampleBy{AlterPos: pos, StatementEnd: statementEnd, IsRemove: isRemove}
	if !isRemove {
		var err error
		if alter.Expr, err = p.parseExpr(p.Pos()); err != nil {
			return nil, err
		}
		alter.StatementEnd = alter.Expr.End()
	}
	return alter, nil
}

// parseAlterTableStatistics parses what follows ADD, MODIFY, DROP, CLEAR or MATERIALIZE.
func (p *Parser) parseAlterTableStatistics(pos Pos, action string) (AlterTableClause, error) {
	statementEnd := p.End()
	if err := p.expectKeyword(KeywordStatistics); err != nil {
		return nil, err
	}
	alter := &AlterTableStatistics{AlterPos: pos, StatementEnd: statementEnd, Action: action}
	var err error
	switch action {
	case KeywordAdd:
		alter.IfNotExists, err = p.tryParseIfNotExists()
	case KeywordDrop, KeywordClear, KeywordMaterialize:
		alter.IfExists, err = p.tryParseIfExists()
	}
	if err != nil {
		return nil, err
	}

	if p.matchKeyword(KeywordAll) {
		alter.All = true
		alter.StatementEnd = p.End()
		_ = p.lexer.consumeToken()
	} else {
		for {
			column, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			alter.Columns = append(alter.Columns, column)
			alter.StatementEnd = column.End()
			if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
				return nil, err
			} else if token == nil {
				break
			}
		}
	}

	if action == KeywordAdd || action == KeywordModify {
		if err := p.expectKeyword(KeywordType); err != nil {
			return nil, err
		}
		for {
			statisticsType, err := p.parseExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			alter.Types = append(alter.Types, statisticsType)
			alter.StatementEnd = statisticsType.End()
			if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
				return nil, err
			} else if token == nil {
				break
			}
		}
	}

	// IN PARTITION goes with named columns, not with ALL.
	if (action == KeywordClear || action == KeywordMaterialize) && !alter.All {
		if p.tryConsumeKeywords(KeywordIn) {
			if alter.Partition, err = p.parsePartitionClause(p.Pos()); err != nil {
				return nil, err
			}
			alter.StatementEnd = alter.Partition.End()
		}
	}
	return alter, nil
}
