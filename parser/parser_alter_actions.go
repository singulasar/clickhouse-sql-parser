package parser

import (
	"fmt"
	"strings"
)

func (p *Parser) parseAlterTableFetch(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordFetch); err != nil {
		return nil, err
	}
	alter := &AlterTableFetch{FetchPos: pos}
	var err error
	if alter.Partition, alter.Part, err = p.parsePartitionOrPart(); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}
	if alter.From, err = p.parseString(p.Pos()); err != nil {
		return nil, err
	}
	alter.StatementEnd = alter.From.End()
	return alter, nil
}

func (p *Parser) parseAlterTableMove(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordMove); err != nil {
		return nil, err
	}
	alter := &AlterTableMove{MovePos: pos}
	var err error
	if alter.Partition, alter.Part, err = p.parsePartitionOrPart(); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	if !p.matchOneOfKeywords(KeywordDisk, KeywordVolume, KeywordTable) {
		return nil, fmt.Errorf("expected DISK, VOLUME or TABLE after TO, got %q", p.currentTokenString())
	}
	alter.TargetKind = strings.ToUpper(p.current().String)
	_ = p.lexer.consumeToken()
	if alter.TargetKind == KeywordTable {
		if alter.Part != nil {
			return nil, fmt.Errorf("a part cannot be moved to a table")
		}
		if alter.Target, err = p.parseTableIdentifier(p.Pos()); err != nil {
			return nil, err
		}
	} else if alter.Target, err = p.parseString(p.Pos()); err != nil {
		return nil, err
	}
	alter.StatementEnd = alter.Target.End()
	return alter, nil
}

func (p *Parser) parseAlterTableForgetPartition(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordForget); err != nil {
		return nil, err
	}
	partition, err := p.parsePartitionClause(p.Pos())
	if err != nil {
		return nil, err
	}
	return &AlterTableForgetPartition{ForgetPos: pos, Partition: partition}, nil
}

func (p *Parser) parseAlterTableApplyDeletedMask(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordApply); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordDeleted); err != nil {
		return nil, err
	}
	statementEnd := p.End()
	if err := p.expectKeyword(KeywordMask); err != nil {
		return nil, err
	}
	partition, err := p.tryParseInPartition()
	if err != nil {
		return nil, err
	}
	if partition != nil {
		statementEnd = partition.End()
	}
	return &AlterTableApplyDeletedMask{ApplyPos: pos, StatementEnd: statementEnd, Partition: partition}, nil
}

func (p *Parser) parseAlterTableMaterializeTTL(pos Pos) (AlterTableClause, error) {
	statementEnd := p.End()
	if err := p.expectKeyword(KeywordTtl); err != nil {
		return nil, err
	}
	partition, err := p.tryParseInPartition()
	if err != nil {
		return nil, err
	}
	if partition != nil {
		statementEnd = partition.End()
	}
	return &AlterTableMaterializeTTL{MaterializedPos: pos, StatementEnd: statementEnd, Partition: partition}, nil
}

func (p *Parser) parseAlterTableMaterializeColumn(pos Pos) (AlterTableClause, error) {
	if err := p.expectKeyword(KeywordColumn); err != nil {
		return nil, err
	}
	column, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	statementEnd := column.End()
	partition, err := p.tryParseInPartition()
	if err != nil {
		return nil, err
	}
	if partition != nil {
		statementEnd = partition.End()
	}
	return &AlterTableMaterializeColumn{
		MaterializedPos: pos,
		StatementEnd:    statementEnd,
		ColumnName:      column,
		Partition:       partition,
	}, nil
}

// tryParseInPartition parses the optional IN PARTITION partition at the end of several ALTER actions.
func (p *Parser) tryParseInPartition() (*PartitionClause, error) {
	if !p.tryConsumeKeywords(KeywordIn) {
		return nil, nil // nolint
	}
	return p.parsePartitionClause(p.Pos())
}
