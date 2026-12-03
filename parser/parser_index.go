package parser

func (p *Parser) parseCreateIndex(pos Pos) (*CreateIndex, error) {
	isUnique := p.tryConsumeKeywords(KeywordUnique)
	if err := p.expectKeyword(KeywordIndex); err != nil {
		return nil, err
	}
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordOn); err != nil {
		return nil, err
	}
	table, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	columnExpr, err := p.parseColumnsExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	statementEnd := columnExpr.End()

	var columnType Expr
	if p.tryConsumeKeywords(KeywordType) {
		if columnType, err = p.parseColumnType(p.Pos()); err != nil {
			return nil, err
		}
		statementEnd = columnType.End()
	}
	var granularity *NumberLiteral
	if p.tryConsumeKeywords(KeywordGranularity) {
		if granularity, err = p.parseDecimal(p.Pos()); err != nil {
			return nil, err
		}
		statementEnd = granularity.End()
	}

	return &CreateIndex{
		CreatePos:    pos,
		StatementEnd: statementEnd,
		IsUnique:     isUnique,
		IfNotExists:  ifNotExists,
		Name:         name,
		Table:        table,
		OnCluster:    onCluster,
		ColumnExpr:   columnExpr,
		ColumnType:   columnType,
		Granularity:  granularity,
	}, nil
}

func (p *Parser) parseDropIndex(pos Pos) (*DropIndex, error) {
	if err := p.expectKeyword(KeywordIndex); err != nil {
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
	if err := p.expectKeyword(KeywordOn); err != nil {
		return nil, err
	}
	table, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	statementEnd := table.End()

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		statementEnd = onCluster.End()
	}

	return &DropIndex{
		DropPos:      pos,
		StatementEnd: statementEnd,
		IfExists:     ifExists,
		Name:         name,
		Table:        table,
		OnCluster:    onCluster,
	}, nil
}
