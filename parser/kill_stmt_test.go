package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKillStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"KILL QUERY WHERE user = 'default'",
		"KILL QUERY ON CLUSTER c WHERE query_id = 'abc' SYNC",
		"KILL MUTATION WHERE database = 'db' ASYNC",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
