package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExchangeAndUndropEnd(t *testing.T) {
	for _, sql := range []string{
		"EXCHANGE DICTIONARIES a AND b ON CLUSTER c",
		"UNDROP TABLE t UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0'",
		"UNDROP TABLE t UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0' ON CLUSTER c",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
