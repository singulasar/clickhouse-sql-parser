package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackupRestoreEnd(t *testing.T) {
	for _, sql := range []string{
		"BACKUP TABLE t TO Null",
		"BACKUP TABLE t TO Null ASYNC",
		"BACKUP TABLE t TO Null SETTINGS a = 1 SYNC",
		"RESTORE ALL EXCEPT DATABASES d FROM Null",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
