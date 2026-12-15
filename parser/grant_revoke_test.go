package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGrantRevokeEnd(t *testing.T) {
	for _, sql := range []string{
		"GRANT r1 TO u WITH ADMIN OPTION",
		"GRANT r1 TO u WITH REPLACE OPTION",
		"REVOKE SELECT ON db.t FROM ALL EXCEPT u",
		"REVOKE ADMIN OPTION FOR r1, r2 FROM u, v",
		"REVOKE r1 FROM u ON CLUSTER c",
		"GRANT r1 TO u WITH ADMIN OPTION WITH REPLACE OPTION ON CLUSTER c",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
