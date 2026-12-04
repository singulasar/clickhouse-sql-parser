package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAlterTableColumnsEnd(t *testing.T) {
	for _, sql := range []string{
		"ALTER TABLE t ADD COLUMN x UInt8 FIRST",
		"ALTER TABLE t ADD INDEX i a TYPE minmax GRANULARITY 1 FIRST",
		"ALTER TABLE t ADD PROJECTION p (SELECT a ORDER BY a) FIRST",
		"ALTER TABLE t MODIFY COLUMN a UInt8 AFTER b",
		"ALTER TABLE t MODIFY COLUMN a MODIFY SETTING x = 1",
		"ALTER TABLE t MODIFY COLUMN a RESET SETTING x, y",
		"ALTER TABLE t COMMENT COLUMN a 'x'",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}

// ClickHouse reads MODIFY SETTINGS after a column name as a type called MODIFY and the query's SETTINGS.
func TestAlterTableModifyColumnSettingsIsQuerySettings(t *testing.T) {
	alter, ok := parseOneStmt(t, "ALTER TABLE t MODIFY COLUMN c MODIFY SETTINGS a = 1").(*AlterTable)
	require.True(t, ok)
	require.Len(t, alter.AlterExprs, 1)
	require.IsType(t, &AlterTableModifyColumn{}, alter.AlterExprs[0])
	require.NotNil(t, alter.Settings)
}
