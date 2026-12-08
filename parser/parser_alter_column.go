package parser

// tryParseModifyColumnSetting parses MODIFY COLUMN column MODIFY|RESET SETTING ..., which is told from a column
// definition by the MODIFY or RESET SETTING after the column name. It returns nil, and reads nothing, for a definition.
func (p *Parser) tryParseModifyColumnSetting(pos Pos, ifExists bool) (*AlterTableModifyColumnSetting, error) {
	savedState := p.lexer.saveState()
	name, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil || !p.matchOneOfKeywords(KeywordModify, KeywordReset) {
		p.lexer.restoreState(savedState)
		return nil, nil // nolint
	}
	isReset := p.matchKeyword(KeywordReset)
	_ = p.lexer.consumeToken()
	if !p.tryConsumeKeywords(KeywordSetting) {
		p.lexer.restoreState(savedState)
		return nil, nil // nolint
	}

	alter := &AlterTableModifyColumnSetting{ModifyPos: pos, IfExists: ifExists, ColumnName: name}
	if isReset {
		for {
			setting, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			alter.ResetSettings = append(alter.ResetSettings, setting)
			alter.StatementEnd = setting.End()
			if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
				return nil, err
			} else if token == nil {
				return alter, nil
			}
		}
	}
	if alter.Settings, err = p.parseSettingsList(p.Pos()); err != nil {
		return nil, err
	}
	alter.StatementEnd = alter.Settings[len(alter.Settings)-1].End()
	return alter, nil
}

func (p *Parser) parseAlterTableCommentColumn(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordComment); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordColumn); err != nil {
		return nil, err
	}
	ifExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}
	column, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	comment, err := p.parseString(p.Pos())
	if err != nil {
		return nil, err
	}
	return &AlterTableCommentColumn{CommentPos: pos, IfExists: ifExists, ColumnName: column, Comment: comment}, nil
}
