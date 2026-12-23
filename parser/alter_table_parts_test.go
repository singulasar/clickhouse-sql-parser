package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAlterTablePartsEnd(t *testing.T) {
	for _, sql := range []string{
		"ALTER TABLE t DROP PART 'a'",
		"ALTER TABLE t FREEZE WITH NAME 'n'",
		"ALTER TABLE t UNFREEZE PARTITION 'p' WITH NAME 'n'",
		"ALTER TABLE t DROP DETACHED PARTITION ALL",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
